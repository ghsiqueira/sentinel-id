package services

import (
	"context"
	"net/http"
	"sentinel-id/internal/models"
	"sentinel-id/internal/security"
	"strings"
	"time"

	"github.com/google/uuid"
)

var errMFACode = fail(http.StatusForbidden, "invalid_code", "Código inválido ou já utilizado")

type MFASetup struct {
	Secret string `json:"secret"`
	URL    string `json:"otpauth_url"`
}

func (s *Service) SetupMFA(ctx context.Context, userID uuid.UUID, password string) (*MFASetup, error) {
	user, err := s.confirmPassword(ctx, userID, password)
	if err != nil {
		return nil, err
	}
	secret := security.NewTOTPSecret()
	if err := s.Repo.Users.SetPendingTOTP(ctx, userID, s.Box.Seal(secret, userID.String())); err != nil {
		return nil, orNotFound(err, fail(http.StatusConflict, "mfa_already_enabled", "A verificação em duas etapas já está ativa"))
	}
	return &MFASetup{secret, security.TOTPURL(secret, user.Email)}, nil
}

// EnableMFA confirma o primeiro código e devolve os códigos de recuperação, mostrados uma única vez.
func (s *Service) EnableMFA(ctx context.Context, userID uuid.UUID, code string, c Client) ([]string, error) {
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, errSession)
	}
	if user.TOTPSecret == nil || user.MFAEnabled {
		return nil, fail(http.StatusConflict, "mfa_not_pending", "Inicie a configuração novamente")
	}
	if err := s.checkTOTP(ctx, user, code); err != nil {
		return nil, err
	}
	codes, hashes := make([]string, 8), make([][]byte, 8)
	for i := range codes {
		raw := strings.ToLower(security.NewTOTPSecret()[:16]) // base32: 80 bits
		codes[i] = raw[:4] + "-" + raw[4:8] + "-" + raw[8:12] + "-" + raw[12:]
		hashes[i] = security.Hash(raw)
	}
	if err := s.Repo.Users.EnableMFA(ctx, userID, hashes); err != nil {
		return nil, err
	}
	s.audit(ctx, userID, "MFA_ENABLED", c, nil)
	return codes, nil
}

func (s *Service) DisableMFA(ctx context.Context, userID uuid.UUID, password, code string, c Client) error {
	user, err := s.confirmPassword(ctx, userID, password)
	if err != nil {
		return err
	}
	if !user.MFAEnabled {
		return nil
	}
	if err := s.checkSecondFactor(ctx, user, code, c); err != nil {
		return err
	}
	if err := s.Repo.Users.DisableMFA(ctx, userID); err != nil {
		return err
	}
	s.audit(ctx, userID, "MFA_DISABLED", c, nil)
	return nil
}

func (s *Service) VerifyMFA(ctx context.Context, mfaToken, code string, c Client) (*TokenPair, error) {
	userID, err := s.Tokens.ParseMFA(mfaToken)
	if err != nil {
		return nil, fail(http.StatusUnauthorized, "mfa_expired", "Tempo esgotado. Entre com a senha novamente")
	}
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, errCredentials)
	}
	if err := s.checkSecondFactor(ctx, user, code, c); err != nil {
		return nil, err
	}
	return s.startSession(ctx, userID, "LOGIN_MFA_SUCCESS", c)
}

func (s *Service) checkTOTP(ctx context.Context, user *models.User, code string) error {
	if err := s.limit(ctx, "mfa:"+user.ID.String(), 5, 15*time.Minute); err != nil {
		return err
	}
	if user.TOTPSecret == nil {
		return errMFACode
	}
	secret, err := s.Box.Open(*user.TOTPSecret, user.ID.String())
	if err != nil {
		return err
	}
	step, ok := security.MatchTOTP(secret, strings.TrimSpace(code), time.Now())
	if !ok {
		return errMFACode
	}
	if err := s.Repo.Users.UseTOTPStep(ctx, user.ID, step); err != nil {
		return orNotFound(err, errMFACode)
	}
	s.Limiter.Reset(ctx, "mfa:"+user.ID.String())
	return nil
}

// checkSecondFactor aceita o código do app ou um código de recuperação.
func (s *Service) checkSecondFactor(ctx context.Context, user *models.User, code string, c Client) error {
	normalized := strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(code))
	if len(normalized) != 16 {
		err := s.checkTOTP(ctx, user, normalized)
		if err == errMFACode {
			s.audit(ctx, user.ID, "MFA_FAILED", c, nil)
		}
		return err
	}
	if err := s.limit(ctx, "mfa:"+user.ID.String(), 5, 15*time.Minute); err != nil {
		return err
	}
	if err := s.Repo.Users.UseRecoveryCode(ctx, user.ID, security.Hash(normalized)); err != nil {
		return orNotFound(err, errMFACode)
	}
	s.audit(ctx, user.ID, "RECOVERY_CODE_USED", c, nil)
	return nil
}
