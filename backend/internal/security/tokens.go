// Package security reúne a criptografia usada pela autenticação.
package security

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTTL = 15 * time.Minute
	MFATTL    = 5 * time.Minute
	LogoutTTL = 2 * time.Minute // sobra para o app acordar

	typeAccess = "access"
	typeMFA    = "mfa"
	typeOAuth  = "oauth"
)

// RandomToken devolve 256 bits aleatórios em base64url.
func RandomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Hash serve só para segredos de alta entropia; senhas usam Argon2id.
func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

type Claims struct {
	jwt.RegisteredClaims
	Type      string `json:"typ"`
	SessionID string `json:"sid,omitempty"`
	Scope     string `json:"scope,omitempty"`
}

type IDClaims struct {
	jwt.RegisteredClaims
	Nonce string `json:"nonce,omitempty"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

type Tokens struct {
	secret []byte
	issuer string
	key    *ecdsa.PrivateKey
	kid    string
}

func NewTokens(secret, issuer string, key *ecdsa.PrivateKey) (*Tokens, error) {
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, err
	}
	return &Tokens{
		secret: []byte(secret), issuer: issuer, key: key,
		kid: base64.RawURLEncoding.EncodeToString(Hash(string(der))[:12]),
	}, nil
}

func (t *Tokens) registered(userID uuid.UUID, ttl time.Duration) jwt.RegisteredClaims {
	now := time.Now()
	return jwt.RegisteredClaims{
		ID: uuid.NewString(), Subject: userID.String(), Issuer: t.issuer,
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
}

func (t *Tokens) Access(userID, sessionID uuid.UUID) (string, error) {
	c := Claims{RegisteredClaims: t.registered(userID, AccessTTL), Type: typeAccess, SessionID: sessionID.String()}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}

// MFA emite o comprovante de que a senha já foi aceita e falta o segundo fator.
func (t *Tokens) MFA(userID uuid.UUID) (string, error) {
	c := Claims{RegisteredClaims: t.registered(userID, MFATTL), Type: typeMFA}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}

func (t *Tokens) signES256(c jwt.Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodES256, c)
	token.Header["kid"] = t.kid
	return token.SignedString(t.key)
}

func (t *Tokens) OAuthAccess(userID, sessionID uuid.UUID, clientID, scope string) (string, error) {
	c := Claims{RegisteredClaims: t.registered(userID, AccessTTL), Type: typeOAuth, SessionID: sessionID.String(), Scope: scope}
	c.Audience = jwt.ClaimStrings{clientID}
	return t.signES256(c)
}

func (t *Tokens) ID(userID uuid.UUID, clientID, nonce, name, email string) (string, error) {
	c := IDClaims{RegisteredClaims: t.registered(userID, AccessTTL), Nonce: nonce, Name: name, Email: email}
	c.Audience = jwt.ClaimStrings{clientID}
	return t.signES256(c)
}

// logoutClaims é o logout token do OpenID Connect Back-Channel Logout: o app encerra as sessões do sub.
type logoutClaims struct {
	jwt.RegisteredClaims
	Events map[string]struct{} `json:"events"`
}

func (t *Tokens) Logout(userID uuid.UUID, clientID string) (string, error) {
	c := logoutClaims{t.registered(userID, LogoutTTL), map[string]struct{}{"http://schemas.openid.net/event/backchannel-logout": {}}}
	c.Audience = jwt.ClaimStrings{clientID}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, c)
	token.Header["kid"], token.Header["typ"] = t.kid, "logout+jwt"
	return token.SignedString(t.key)
}

func (t *Tokens) parse(raw, typ string) (userID uuid.UUID, c Claims, err error) {
	method, key := jwt.SigningMethodHS256.Alg(), any(t.secret)
	if typ == typeOAuth {
		method, key = jwt.SigningMethodES256.Alg(), &t.key.PublicKey
	}
	_, err = jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{method}), jwt.WithIssuer(t.issuer), jwt.WithExpirationRequired())
	if err != nil {
		return
	}
	if c.Type != typ {
		return userID, c, errors.New("tipo de token inesperado")
	}
	userID, err = uuid.Parse(c.Subject)
	return
}

func (t *Tokens) parseSession(raw, typ string) (userID, sessionID uuid.UUID, scope string, err error) {
	userID, c, err := t.parse(raw, typ)
	if err != nil {
		return
	}
	sessionID, err = uuid.Parse(c.SessionID)
	return userID, sessionID, c.Scope, err
}

func (t *Tokens) ParseAccess(raw string) (userID, sessionID uuid.UUID, err error) {
	userID, sessionID, _, err = t.parseSession(raw, typeAccess)
	return
}

func (t *Tokens) ParseOAuth(raw string) (userID, sessionID uuid.UUID, scope string, err error) {
	return t.parseSession(raw, typeOAuth)
}

func (t *Tokens) ParseMFA(raw string) (uuid.UUID, error) {
	userID, _, err := t.parse(raw, typeMFA)
	return userID, err
}

// JWKS publica a chave com que terceiros verificam os ID tokens.
func (t *Tokens) JWKS() map[string]any {
	pub, err := t.key.PublicKey.ECDH()
	if err != nil {
		return map[string]any{"keys": []any{}}
	}
	point := pub.Bytes() // 0x04 || X || Y
	return map[string]any{"keys": []any{map[string]string{
		"kty": "EC", "crv": "P-256", "use": "sig", "alg": "ES256", "kid": t.kid,
		"x": base64.RawURLEncoding.EncodeToString(point[1:33]),
		"y": base64.RawURLEncoding.EncodeToString(point[33:]),
	}}}
}

// SigningKey deriva do segredo mestre a chave ES256 dos ID tokens, para que ela
// sobreviva a reinícios sem precisar de disco.
func SigningKey(masterSecret string) (*ecdsa.PrivateKey, error) {
	// 48 bytes reduzidos a [1, n-1] deixam o viés desprezível (FIPS 186-5, A.2.1).
	raw, err := hkdf.Key(sha256.New, []byte(masterSecret), nil, "sentinel-id/oidc-signing-key", 48)
	if err != nil {
		return nil, err
	}
	curve, one := elliptic.P256(), big.NewInt(1)
	d := new(big.Int).SetBytes(raw)
	d.Mod(d, new(big.Int).Sub(curve.Params().N, one)).Add(d, one)
	return ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, 32)))
}
