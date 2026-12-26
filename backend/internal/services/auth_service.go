package services

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"sentinel-id/internal/models"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// LoginResult traz os tokens ou, com MFA ligado, só o mfa_token para a segunda etapa.
type LoginResult struct {
	*TokenPair
	MFARequired bool   `json:"mfa_required"`
	MFAToken    string `json:"mfa_token,omitempty"`
}

type RegisterInput struct {
	FullName string `json:"full_name" binding:"required,max=255"`
	Email    string `json:"email" binding:"required,email,max=255"`
	CPF      string `json:"cpf" binding:"required"`
	Password string `json:"password" binding:"required,max=128"`
}

var nonDigits = regexp.MustCompile(`\D`)

func (s *Service) Register(ctx context.Context, in RegisterInput, c Client) (*models.User, error) {
	if err := s.limit(ctx, "register:"+c.IP, 10, time.Hour); err != nil {
		return nil, err
	}
	if !security.IsCPFValid(in.CPF) {
		return nil, fail(http.StatusBadRequest, "invalid_cpf", "CPF inválido")
	}
	if !security.IsPasswordStrong(in.Password) {
		return nil, errWeakPassword
	}
	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		FullName: strings.TrimSpace(in.FullName), Email: strings.ToLower(strings.TrimSpace(in.Email)),
		CPF: nonDigits.ReplaceAllString(in.CPF, ""), PasswordHash: hash,
	}
	if err := s.Repo.Users.Create(ctx, user); err != nil {
		if errors.Is(err, repositories.ErrDuplicate) {
			return nil, fail(http.StatusConflict, "already_registered", "E-mail ou CPF já cadastrado")
		}
		return nil, err
	}
	s.audit(ctx, user.ID, "REGISTERED", c, nil)
	return user, nil
}

// dummyHash faz o login de um e-mail inexistente custar o mesmo que o de um existente.
var dummyHash = sync.OnceValue(func() string {
	hash, _ := security.HashPassword(security.RandomToken())
	return hash
})

func (s *Service) Login(ctx context.Context, email, password string, c Client) (*LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	pairKey := "login:" + c.IP + ":" + email
	if err := s.limit(ctx, "login-ip:"+c.IP, 30, 15*time.Minute); err != nil {
		return nil, err
	}
	if err := s.limit(ctx, pairKey, 5, 15*time.Minute); err != nil {
		return nil, err
	}

	user, err := s.Repo.Users.ByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		security.VerifyPassword(password, dummyHash())
		return nil, errCredentials
	}
	if err != nil {
		return nil, err
	}
	if ok, err := security.VerifyPassword(password, user.PasswordHash); err != nil || !ok {
		s.audit(ctx, user.ID, "LOGIN_FAILED", c, map[string]string{"reason": "invalid_password"})
		return nil, errCredentials
	}
	s.Limiter.Reset(ctx, pairKey)

	if user.MFAEnabled {
		token, err := s.Tokens.MFA(user.ID)
		return &LoginResult{MFARequired: true, MFAToken: token}, err
	}
	pair, err := s.startSession(ctx, user.ID, "LOGIN_SUCCESS", c)
	return &LoginResult{TokenPair: pair}, err
}

func (s *Service) startSession(ctx context.Context, userID uuid.UUID, action string, c Client) (*TokenPair, error) {
	session := models.Session{
		ID: uuid.New(), UserID: userID, DeviceInfo: c.UserAgent, IPAddress: c.IP,
		Location: s.locate(ctx, c.IP), ExpiresAt: time.Now().Add(SessionTTL),
	}
	refresh := security.RandomToken()
	if err := s.Repo.Sessions.Create(ctx, session, security.Hash(refresh)); err != nil {
		return nil, err
	}
	device := deviceKey(c.UserAgent)
	known, baseline, err := s.Repo.Audit.KnownLogin(ctx, userID, device, session.Location)
	if err != nil {
		log.Printf("histórico de logins: %v", err)
	}
	s.audit(ctx, userID, action, c, map[string]string{"device": device, "location": session.Location})
	if err == nil && baseline && !known && !approvedByPhone(action) {
		go s.warnNewLogin(context.WithoutCancel(ctx), userID, c.UserAgent, session.Location)
	}
	return s.pair(userID, session.ID, refresh)
}

func (s *Service) pair(userID, sessionID uuid.UUID, refresh string) (*TokenPair, error) {
	access, err := s.Tokens.Access(userID, sessionID)
	return &TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(security.AccessTTL.Seconds())}, err
}

func (s *Service) Refresh(ctx context.Context, refresh string, c Client) (*TokenPair, error) {
	oldHash, next := security.Hash(refresh), security.RandomToken()
	sessionID, userID, err := s.Repo.Sessions.Rotate(ctx, oldHash, security.Hash(next), time.Now().Add(SessionTTL))
	if errors.Is(err, repositories.ErrNotFound) {
		// Token já trocado sendo usado de novo: alguém tem uma cópia. Derruba a sessão.
		if owner, err := s.Repo.Sessions.RevokeReused(ctx, oldHash); err == nil {
			s.audit(ctx, owner, "REFRESH_TOKEN_REUSED", c, nil)
		}
		return nil, errSession
	}
	if err != nil {
		return nil, err
	}
	return s.pair(userID, sessionID, next)
}

func (s *Service) Logout(ctx context.Context, refresh string, c Client) error {
	userID, err := s.Repo.Sessions.RevokeByRefresh(ctx, security.Hash(refresh))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err == nil {
		s.audit(ctx, userID, "LOGOUT", c, nil)
	}
	return err
}

func (s *Service) RevokeSession(ctx context.Context, id string, userID uuid.UUID, c Client) error {
	notFound := fail(http.StatusNotFound, "not_found", "Sessão não encontrada")
	sid, err := uuid.Parse(id)
	if err != nil {
		return notFound
	}
	if err := s.Repo.Sessions.RevokeByID(ctx, sid, userID); err != nil {
		return orNotFound(err, notFound)
	}
	s.audit(ctx, userID, "SESSION_REVOKED", c, map[string]string{"session_id": id})
	return nil
}

func (s *Service) RevokeAll(ctx context.Context, userID uuid.UUID, c Client) error {
	if err := s.Repo.Sessions.RevokeAll(ctx, userID); err != nil {
		return err
	}
	s.audit(ctx, userID, "KILL_SWITCH_ACTIVATED", c, nil)
	s.disconnectAll(ctx, userID, c)
	return nil
}

type Profile struct {
	ID            uuid.UUID             `json:"id"`
	FullName      string                `json:"full_name"`
	Email         string                `json:"email"`
	MFAEnabled    bool                  `json:"mfa_enabled"`
	TrustedDevice *models.TrustedDevice `json:"trusted_device"`
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, errSession)
	}
	device, err := s.Repo.Users.TrustedDevice(ctx, userID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, err
	}
	return &Profile{user.ID, user.FullName, user.Email, user.MFAEnabled, device}, nil
}

// confirmPassword protege mudanças sensíveis contra uma sessão roubada.
func (s *Service) confirmPassword(ctx context.Context, userID uuid.UUID, password string) (*models.User, error) {
	key := "password:" + userID.String()
	if err := s.limit(ctx, key, 5, 15*time.Minute); err != nil {
		return nil, err
	}
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, errSession)
	}
	if ok, err := security.VerifyPassword(password, user.PasswordHash); err != nil || !ok {
		return nil, fail(http.StatusForbidden, "invalid_password", "Senha incorreta")
	}
	s.Limiter.Reset(ctx, key)
	return user, nil
}
