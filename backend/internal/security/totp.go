package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"time"
)

const totpPeriod = 30

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewTOTPSecret() string {
	b := make([]byte, 20)
	rand.Read(b)
	return b32.EncodeToString(b)
}

func TOTPURL(secret, account string) string {
	label := url.PathEscape("Sentinel ID:" + account)
	return "otpauth://totp/" + label + "?secret=" + secret + "&issuer=Sentinel%20ID"
}

// TOTPCode implementa a RFC 6238 (SHA-1, 6 dígitos), o formato dos apps autenticadores.
func TOTPCode(secret string, step int64) (string, error) {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha1.New, key)
	binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000), nil
}

func TOTPStep(t time.Time) int64 { return t.Unix() / totpPeriod }

// MatchTOTP aceita um passo de diferença de relógio e devolve qual passo casou,
// para que o chamador impeça a reutilização do código.
func MatchTOTP(secret, code string, now time.Time) (int64, bool) {
	for _, delta := range []int64{0, -1, 1} {
		step := TOTPStep(now) + delta
		want, err := TOTPCode(secret, step)
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// Box cifra segredos que precisam ser lidos de volta (AES-256-GCM).
type Box struct{ aead cipher.AEAD }

func NewBox(masterSecret string) (*Box, error) {
	key, err := hkdf.Key(sha256.New, []byte(masterSecret), nil, "sentinel-id/totp-secret", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	return &Box{aead}, err
}

// O contexto (ex.: id do usuário) impede trocar o segredo cifrado entre linhas do banco.
func (b *Box) Seal(plain, context string) string {
	return base64.StdEncoding.EncodeToString(b.aead.Seal(nil, nil, []byte(plain), []byte(context)))
}

func (b *Box) Open(sealed, context string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	plain, err := b.aead.Open(nil, nil, raw, []byte(context))
	if err != nil {
		return "", errors.New("não foi possível decifrar o segredo")
	}
	return string(plain), nil
}
