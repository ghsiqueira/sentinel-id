package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"sentinel-id/internal/models"
	"sentinel-id/internal/repositories"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

const ceremonyTTL = 5 * time.Minute

var (
	errPasskeysOff     = fail(http.StatusServiceUnavailable, "passkeys_unavailable", "Passkeys não funcionam neste endereço")
	errPasskeyExpired  = fail(http.StatusBadRequest, "passkey_expired", "Tempo esgotado. Tente de novo")
	errPasskeyRejected = fail(http.StatusBadRequest, "passkey_rejected", "Não foi possível cadastrar esta passkey")
	errPasskeyLogin    = fail(http.StatusUnauthorized, "invalid_passkey", "Passkey não reconhecida. Ela pode ter sido removida da conta")
)

// NewWebAuthn prende as passkeys ao endereço do site. Devolve nil quando ele é um IP, que o padrão não aceita.
func NewWebAuthn(siteURL string) (*webauthn.WebAuthn, error) {
	u, err := url.Parse(siteURL)
	if err != nil {
		return nil, err
	}
	if _, err := netip.ParseAddr(u.Hostname()); err == nil {
		log.Println("AVISO: passkeys desligadas, pois ISSUER_URL é um IP")
		return nil, nil
	}
	return webauthn.New(&webauthn.Config{
		RPID: u.Hostname(), RPDisplayName: "Sentinel ID", RPOrigins: []string{u.Scheme + "://" + u.Host},
		// A passkey dispensa a senha e o segundo fator, então sempre exige biometria ou PIN.
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey: protocol.ResidentKeyRequirementRequired, UserVerification: protocol.VerificationRequired,
		},
		// Alguns gerenciadores de senha mandam extensões que ninguém pediu; nenhuma é usada aqui.
		ExtensionsUnsolicitedOutputPolicy: protocol.UnsolicitedOutputPolicyIgnore,
	})
}

// passkeyUser adapta um usuário à interface da biblioteca.
type passkeyUser struct {
	*models.User
	passkeys []models.Passkey
}

func (u passkeyUser) WebAuthnID() []byte          { return u.ID[:] }
func (u passkeyUser) WebAuthnName() string        { return u.Email }
func (u passkeyUser) WebAuthnDisplayName() string { return u.FullName }
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential {
	list := make([]webauthn.Credential, len(u.passkeys))
	for i, p := range u.passkeys {
		list[i] = p.Credential
	}
	return list
}

// PasskeyCeremony leva ao navegador o desafio que o aparelho vai assinar.
type PasskeyCeremony struct {
	CeremonyID uuid.UUID `json:"ceremony_id"`
	Options    any       `json:"options"`
}

func (s *Service) startCeremony(ctx context.Context, userID *uuid.UUID, options any, session *webauthn.SessionData) (*PasskeyCeremony, error) {
	id := uuid.New()
	if err := s.Repo.Passkeys.StartCeremony(ctx, id, userID, session, time.Now().Add(ceremonyTTL)); err != nil {
		return nil, err
	}
	return &PasskeyCeremony{id, options}, nil
}

// StartPasskey pede a senha: uma sessão roubada não pode criar um acesso permanente.
func (s *Service) StartPasskey(ctx context.Context, userID uuid.UUID, password string) (*PasskeyCeremony, error) {
	if s.WebAuthn == nil {
		return nil, errPasskeysOff
	}
	user, err := s.confirmPassword(ctx, userID, password)
	if err != nil {
		return nil, err
	}
	passkeys, err := s.Repo.Passkeys.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	owner := passkeyUser{user, passkeys}
	creation, session, err := s.WebAuthn.BeginRegistration(owner,
		webauthn.WithExclusions(webauthn.Credentials(owner.WebAuthnCredentials()).CredentialDescriptors()))
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, &userID, creation.Response, session)
}

func (s *Service) AddPasskey(ctx context.Context, userID, ceremonyID uuid.UUID, name string, response json.RawMessage, c Client) error {
	if s.WebAuthn == nil {
		return errPasskeysOff
	}
	session, err := s.Repo.Passkeys.TakeCeremony(ctx, ceremonyID, &userID)
	if err != nil {
		return orNotFound(err, errPasskeyExpired)
	}
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return orNotFound(err, errSession)
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return errPasskeyRejected
	}
	credential, err := s.WebAuthn.CreateCredential(passkeyUser{User: user}, *session, parsed)
	if err != nil {
		return errPasskeyRejected
	}
	if name = strings.TrimSpace(name); name == "" {
		name = "Passkey"
	}
	err = s.Repo.Passkeys.Create(ctx, models.Passkey{ID: credential.ID, UserID: userID, Name: name, Credential: *credential})
	if errors.Is(err, repositories.ErrDuplicate) {
		return errPasskeyRejected
	}
	if err == nil {
		s.audit(ctx, userID, "PASSKEY_ADDED", c, map[string]string{"name": name})
	}
	return err
}

func (s *Service) RemovePasskey(ctx context.Context, userID uuid.UUID, id string, c Client) error {
	notFound := fail(http.StatusNotFound, "not_found", "Passkey não encontrada")
	raw, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return notFound
	}
	name, err := s.Repo.Passkeys.Delete(ctx, userID, raw)
	if err != nil {
		return orNotFound(err, notFound)
	}
	s.audit(ctx, userID, "PASSKEY_REMOVED", c, map[string]string{"name": name})
	return nil
}

// StartPasskeyLogin não pergunta o e-mail: é a passkey que diz de quem é a conta.
func (s *Service) StartPasskeyLogin(ctx context.Context, c Client) (*PasskeyCeremony, error) {
	if s.WebAuthn == nil {
		return nil, errPasskeysOff
	}
	if err := s.limit(ctx, "passkey:"+c.IP, 30, 15*time.Minute); err != nil {
		return nil, err
	}
	assertion, session, err := s.WebAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}
	return s.startCeremony(ctx, nil, assertion.Response, session)
}

func (s *Service) PasskeyLogin(ctx context.Context, ceremonyID uuid.UUID, response json.RawMessage, c Client) (*TokenPair, error) {
	if s.WebAuthn == nil {
		return nil, errPasskeysOff
	}
	session, err := s.Repo.Passkeys.TakeCeremony(ctx, ceremonyID, nil)
	if err != nil {
		return nil, orNotFound(err, errPasskeyExpired)
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return nil, errPasskeyLogin
	}
	owner, err := uuid.FromBytes(parsed.Response.UserHandle)
	if err != nil {
		return nil, errPasskeyLogin
	}
	user, err := s.Repo.Users.ByID(ctx, owner)
	if err != nil {
		return nil, orNotFound(err, errPasskeyLogin)
	}
	passkeys, err := s.Repo.Passkeys.ListByUser(ctx, owner)
	if err != nil {
		return nil, err
	}
	_, credential, err := s.WebAuthn.ValidatePasskeyLogin(func(_, _ []byte) (webauthn.User, error) {
		return passkeyUser{user, passkeys}, nil
	}, *session, parsed)
	// Contador que não avança indica uma cópia da chave.
	if err != nil || credential.Authenticator.CloneWarning {
		s.audit(ctx, owner, "LOGIN_PASSKEY_FAILED", c, nil)
		return nil, errPasskeyLogin
	}
	if err := s.Repo.Passkeys.Use(ctx, owner, credential); err != nil {
		return nil, orNotFound(err, errPasskeyLogin)
	}
	return s.startSession(ctx, owner, "LOGIN_PASSKEY_SUCCESS", c)
}
