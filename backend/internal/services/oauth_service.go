package services

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"sentinel-id/internal/models"
	"sentinel-id/internal/security"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const authorizationCodeTTL = time.Minute

type AppInput struct {
	Name         string   `json:"name" binding:"required,max=100"`
	Description  string   `json:"description" binding:"max=500"`
	RedirectURIs []string `json:"redirect_uris" binding:"required,min=1,max=10"`
	Confidential bool     `json:"confidential"`
}

type AppWithSecret struct {
	models.Application
	ClientSecret string `json:"client_secret,omitempty"`
}

func validRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || strings.Contains(raw, "#") {
		return false
	}
	host := u.Hostname()
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	return u.Scheme == "https" || (u.Scheme == "http" && local)
}

func checkRedirects(uris []string) error {
	for _, uri := range uris {
		if !validRedirect(uri) {
			return fail(http.StatusBadRequest, "invalid_redirect_uri", "URI de retorno inválida: use https:// (ou http:// só para localhost), sem #")
		}
	}
	return nil
}

func (s *Service) CreateApp(ctx context.Context, ownerID uuid.UUID, in AppInput, c Client) (*AppWithSecret, error) {
	if err := s.requireOwner(ctx, ownerID); err != nil {
		return nil, err
	}
	if err := checkRedirects(in.RedirectURIs); err != nil {
		return nil, err
	}
	app := &AppWithSecret{Application: models.Application{
		ID: uuid.New(), OwnerID: ownerID, Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description),
		ClientID: "sid_" + security.RandomToken()[:24], Confidential: in.Confidential, RedirectURIs: in.RedirectURIs,
	}}
	if in.Confidential {
		app.ClientSecret = security.RandomToken()
		app.SecretHash = security.Hash(app.ClientSecret)
	}
	if err := s.Repo.OAuth.CreateApp(ctx, &app.Application); err != nil {
		return nil, err
	}
	s.audit(ctx, ownerID, "APP_CREATED", c, map[string]string{"app": app.Name})
	return app, nil
}

var errApp = fail(http.StatusNotFound, "not_found", "Aplicação não encontrada")

func (s *Service) DeleteApp(ctx context.Context, id string, ownerID uuid.UUID, c Client) error {
	appID, err := uuid.Parse(id)
	if err != nil {
		return errApp
	}
	if err := s.Repo.OAuth.DeleteApp(ctx, appID, ownerID); err != nil {
		return orNotFound(err, errApp)
	}
	s.audit(ctx, ownerID, "APP_DELETED", c, map[string]string{"app_id": id})
	return nil
}

func (s *Service) RotateAppSecret(ctx context.Context, id string, ownerID uuid.UUID, c Client) (string, error) {
	appID, err := uuid.Parse(id)
	if err != nil {
		return "", errApp
	}
	secret := security.RandomToken()
	if err := s.Repo.OAuth.RotateSecret(ctx, appID, ownerID, security.Hash(secret)); err != nil {
		return "", orNotFound(err, errApp)
	}
	s.audit(ctx, ownerID, "APP_SECRET_ROTATED", c, map[string]string{"app_id": id})
	return secret, nil
}

type AuthorizeInput struct {
	ResponseType        string `json:"response_type" form:"response_type"`
	ClientID            string `json:"client_id" form:"client_id"`
	RedirectURI         string `json:"redirect_uri" form:"redirect_uri"`
	Scope               string `json:"scope" form:"scope"`
	State               string `json:"state" form:"state"`
	Nonce               string `json:"nonce" form:"nonce"`
	CodeChallenge       string `json:"code_challenge" form:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method" form:"code_challenge_method"`
}

type Consent struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Scopes      []string `json:"scopes"`
	RedirectTo  string   `json:"redirect_host"`
}

var supportedScopes = []string{"openid", "profile", "email"}

func (s *Service) validateAuthorize(ctx context.Context, in AuthorizeInput) (*models.Application, []string, error) {
	app, err := s.Repo.OAuth.AppByClientID(ctx, in.ClientID)
	if err != nil {
		return nil, nil, orNotFound(err, fail(http.StatusBadRequest, "invalid_client", "Aplicação desconhecida"))
	}
	if !slices.Contains(app.RedirectURIs, in.RedirectURI) {
		return nil, nil, fail(http.StatusBadRequest, "invalid_redirect_uri", "Esta URI de retorno não está cadastrada na aplicação")
	}
	if in.ResponseType != "code" {
		return nil, nil, fail(http.StatusBadRequest, "unsupported_response_type", "Só response_type=code é aceito")
	}
	if in.CodeChallengeMethod != "S256" || len(in.CodeChallenge) != 43 {
		return nil, nil, fail(http.StatusBadRequest, "invalid_request", "PKCE com code_challenge_method=S256 é obrigatório")
	}
	var scopes []string
	for _, scope := range supportedScopes {
		if slices.Contains(strings.Fields(in.Scope), scope) {
			scopes = append(scopes, scope)
		}
	}
	if !slices.Contains(scopes, "openid") {
		return nil, nil, fail(http.StatusBadRequest, "invalid_scope", "O escopo openid é obrigatório")
	}
	return app, scopes, nil
}

func (s *Service) AuthorizeInfo(ctx context.Context, in AuthorizeInput) (*Consent, error) {
	app, scopes, err := s.validateAuthorize(ctx, in)
	if err != nil {
		return nil, err
	}
	u, _ := url.Parse(in.RedirectURI)
	return &Consent{app.Name, app.Description, scopes, u.Host}, nil
}

// Authorize devolve a URL para onde o navegador deve voltar após a decisão do usuário.
func (s *Service) Authorize(ctx context.Context, in AuthorizeInput, approved bool, userID, sessionID uuid.UUID, c Client) (string, error) {
	app, scopes, err := s.validateAuthorize(ctx, in)
	if err != nil {
		return "", err
	}
	target, err := url.Parse(in.RedirectURI)
	if err != nil {
		return "", err
	}
	query := target.Query()
	if in.State != "" {
		query.Set("state", in.State)
	}
	if !approved {
		query.Set("error", "access_denied")
		target.RawQuery = query.Encode()
		return target.String(), nil
	}

	code := security.RandomToken()
	err = s.Repo.OAuth.CreateCode(ctx, security.Hash(code), models.AuthorizationCode{
		ApplicationID: app.ID, SessionID: sessionID, UserID: userID, RedirectURI: in.RedirectURI,
		Scope: strings.Join(scopes, " "), Nonce: in.Nonce, CodeChallenge: in.CodeChallenge,
		ExpiresAt: time.Now().Add(authorizationCodeTTL),
	})
	if err != nil {
		return "", err
	}
	s.audit(ctx, userID, "APP_AUTHORIZED", c, map[string]string{
		"app": app.Name, "app_id": app.ID.String(), "location": s.Repo.Sessions.Location(ctx, sessionID)})
	query.Set("code", code)
	target.RawQuery = query.Encode()
	return target.String(), nil
}

type OAuthTokens struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	IDToken     string `json:"id_token"`
	Scope       string `json:"scope"`
}

func (s *Service) ExchangeCode(ctx context.Context, clientID, clientSecret, code, redirectURI, verifier string, c Client) (*OAuthTokens, error) {
	if err := s.limit(ctx, "oauth-token:"+c.IP, 120, time.Minute); err != nil {
		return nil, err
	}
	badClient := fail(http.StatusUnauthorized, "invalid_client", "Credenciais da aplicação inválidas")
	badGrant := fail(http.StatusBadRequest, "invalid_grant", "Código inválido, expirado ou já utilizado")

	app, err := s.Repo.OAuth.AppByClientID(ctx, clientID)
	if err != nil {
		return nil, orNotFound(err, badClient)
	}
	if app.Confidential && subtle.ConstantTimeCompare(security.Hash(clientSecret), app.SecretHash) != 1 {
		return nil, badClient
	}
	grant, err := s.Repo.OAuth.ConsumeCode(ctx, security.Hash(code), app.ID)
	if err != nil {
		return nil, orNotFound(err, badGrant)
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if grant.RedirectURI != redirectURI || subtle.ConstantTimeCompare([]byte(challenge), []byte(grant.CodeChallenge)) != 1 {
		return nil, badGrant
	}

	user, err := s.Repo.Users.ByID(ctx, grant.UserID)
	if err != nil {
		return nil, orNotFound(err, badGrant)
	}
	access, err := s.Tokens.OAuthAccess(user.ID, grant.SessionID, app.ClientID, grant.Scope)
	if err != nil {
		return nil, err
	}
	name, email := releasedClaims(user, grant.Scope)
	idToken, err := s.Tokens.ID(user.ID, app.ClientID, grant.Nonce, name, email)
	if err != nil {
		return nil, err
	}
	return &OAuthTokens{access, "Bearer", int(security.AccessTTL.Seconds()), idToken, grant.Scope}, nil
}

// releasedClaims entrega só o que o usuário consentiu.
func releasedClaims(user *models.User, scope string) (name, email string) {
	scopes := strings.Fields(scope)
	if slices.Contains(scopes, "profile") {
		name = user.FullName
	}
	if slices.Contains(scopes, "email") {
		email = user.Email
	}
	return
}

func (s *Service) UserInfo(ctx context.Context, token string) (map[string]string, error) {
	invalid := fail(http.StatusUnauthorized, "invalid_token", "Token inválido ou expirado")
	userID, sessionID, scope, err := s.Tokens.ParseOAuth(token)
	if err != nil {
		return nil, invalid
	}
	active, err := s.Repo.Sessions.Active(ctx, sessionID, userID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, invalid
	}
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, invalid)
	}
	info := map[string]string{"sub": user.ID.String()}
	name, email := releasedClaims(user, scope)
	if name != "" {
		info["name"] = name
	}
	if email != "" {
		info["email"] = email
	}
	return info, nil
}
