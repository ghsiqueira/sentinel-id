package services

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"sentinel-id/internal/models"
	"sentinel-id/internal/push"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"strings"
	"time"

	"github.com/google/uuid"
)

const loginRequestTTL = 2 * time.Minute

var (
	errRequest   = fail(http.StatusNotFound, "request_not_found", "Pedido de login expirado ou já respondido")
	errUntrusted = fail(http.StatusForbidden, "untrusted_device", "Este aparelho não é o dispositivo de confiança da conta")
)

// ApprovalMessage é o texto exato que o celular assina para liberar um login.
func ApprovalMessage(id uuid.UUID, challenge string) []byte {
	return []byte("sentinel-login-approval:v1:" + id.String() + ":" + challenge)
}

// StartedLogin é entregue só ao navegador que pediu o login. O poll_token nunca
// aparece no QR: fotografar o código não permite receber a sessão.
type StartedLogin struct {
	RequestID uuid.UUID `json:"request_id"`
	PollToken string    `json:"poll_token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Service) StartQR(ctx context.Context, c Client) (*StartedLogin, error) {
	if err := s.limit(ctx, "qr:"+c.IP, 30, 15*time.Minute); err != nil {
		return nil, err
	}
	return s.startRequest(ctx, models.KindQR, nil, c)
}

// StartPrompt responde igual exista ou não a conta, para não revelar e-mails cadastrados.
func (s *Service) StartPrompt(ctx context.Context, email string, c Client) (*StartedLogin, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := s.limit(ctx, "prompt-ip:"+c.IP, 10, 15*time.Minute); err != nil {
		return nil, err
	}
	if err := s.limit(ctx, "prompt:"+email, 5, 15*time.Minute); err != nil {
		return nil, err
	}
	var userID *uuid.UUID
	user, err := s.Repo.Users.ByEmail(ctx, email)
	if err == nil {
		userID = &user.ID
	} else if !errors.Is(err, repositories.ErrNotFound) {
		return nil, err
	}
	started, err := s.startRequest(ctx, models.KindPrompt, userID, c)
	if err == nil && userID != nil && s.Push != nil {
		// Em segundo plano: o tempo de resposta não pode revelar se a conta existe.
		go s.notifyLogin(context.WithoutCancel(ctx), *userID)
	}
	return started, err
}

func (s *Service) notifyLogin(ctx context.Context, userID uuid.UUID) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	token, err := s.Repo.Users.PushToken(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return
	}
	if err == nil {
		err = s.Push.Send(ctx, push.Message{
			Token: token, Title: "É você tentando entrar?", Body: "Toque para conferir e aprovar ou bloquear.",
		}, loginRequestTTL)
	}
	if errors.Is(err, push.ErrUnregistered) {
		err = s.Repo.Users.ForgetPushToken(ctx, userID, token)
	}
	if err != nil {
		log.Printf("aviso de login não enviado: %v", err)
	}
}

// PushTokenMessage é o texto que o celular assina para registrar onde recebe avisos.
func PushTokenMessage(token string) []byte { return []byte("sentinel-push-token:v1:" + token) }

// SetPushToken exige a chave do celular de confiança, para uma sessão roubada não desviar os avisos.
func (s *Service) SetPushToken(ctx context.Context, userID uuid.UUID, token, signature string) error {
	device, err := s.Repo.Users.TrustedDevice(ctx, userID)
	if err != nil {
		return orNotFound(err, errUntrusted)
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || !ed25519.Verify(device.PublicKey, PushTokenMessage(token), sig) {
		return errUntrusted
	}
	return orNotFound(s.Repo.Users.SetPushToken(ctx, userID, token), errUntrusted)
}

func (s *Service) startRequest(ctx context.Context, kind string, userID *uuid.UUID, c Client) (*StartedLogin, error) {
	poll := security.RandomToken()
	q := models.LoginRequest{
		ID: uuid.New(), Kind: kind, Status: models.StatusPending, UserID: userID, PollHash: security.Hash(poll),
		Challenge: security.RandomToken(), DeviceInfo: c.UserAgent, IPAddress: c.IP,
		Location: s.locate(ctx, c.IP), ExpiresAt: time.Now().Add(loginRequestTTL),
	}
	if err := s.Repo.LoginRequests.Create(ctx, q); err != nil {
		return nil, err
	}
	return &StartedLogin{q.ID, poll, q.ExpiresAt}, nil
}

func (s *Service) PendingPrompt(ctx context.Context, userID uuid.UUID) (*models.LoginRequest, error) {
	q, err := s.Repo.LoginRequests.NextPrompt(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	return q, err
}

func (s *Service) LoginRequest(ctx context.Context, id string, userID uuid.UUID) (*models.LoginRequest, error) {
	rid, err := uuid.Parse(id)
	if err != nil {
		return nil, errRequest
	}
	q, err := s.Repo.LoginRequests.Pending(ctx, rid, userID)
	return q, orNotFound(err, errRequest)
}

// Approve exige a assinatura do dispositivo de confiança: só ter uma sessão não basta.
func (s *Service) Approve(ctx context.Context, id string, userID uuid.UUID, signature string, c Client) error {
	q, err := s.LoginRequest(ctx, id, userID)
	if err != nil {
		return err
	}
	device, err := s.Repo.Users.TrustedDevice(ctx, userID)
	if err != nil {
		return orNotFound(err, errUntrusted)
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || !ed25519.Verify(device.PublicKey, ApprovalMessage(q.ID, q.Challenge), sig) {
		s.audit(ctx, userID, "LOGIN_APPROVAL_FAILED", c, map[string]string{"reason": "invalid_signature"})
		return errUntrusted
	}
	if err := s.Repo.LoginRequests.Decide(ctx, q.ID, userID, models.StatusApproved); err != nil {
		return orNotFound(err, errRequest)
	}
	s.audit(ctx, userID, "LOGIN_APPROVED", c, map[string]string{"request_ip": q.IPAddress})
	return nil
}

func (s *Service) Reject(ctx context.Context, id string, userID uuid.UUID, c Client) error {
	q, err := s.LoginRequest(ctx, id, userID)
	if err != nil {
		return err
	}
	if err := s.Repo.LoginRequests.Decide(ctx, q.ID, userID, models.StatusRejected); err != nil {
		return orNotFound(err, errRequest)
	}
	s.audit(ctx, userID, "LOGIN_REJECTED", c, map[string]string{"request_ip": q.IPAddress})
	return nil
}

// Poll devolve o estado do pedido e, uma única vez, os tokens quando aprovado.
func (s *Service) Poll(ctx context.Context, id uuid.UUID, pollToken string, c Client) (string, *TokenPair, error) {
	q, err := s.Repo.LoginRequests.ForPoll(ctx, id, security.Hash(pollToken))
	if err != nil {
		return "", nil, orNotFound(err, errRequest)
	}
	if q.Status != models.StatusApproved || q.UserID == nil {
		return q.Status, nil, nil
	}
	if err := s.Repo.LoginRequests.Claim(ctx, q.ID); err != nil {
		return "", nil, orNotFound(err, errRequest)
	}
	pair, err := s.startSession(ctx, *q.UserID, "LOGIN_"+q.Kind+"_SUCCESS", c)
	return models.StatusApproved, pair, err
}

func (s *Service) TrustDevice(ctx context.Context, userID uuid.UUID, name, publicKey, password string, c Client) error {
	key, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return fail(http.StatusBadRequest, "invalid_key", "Chave pública inválida")
	}
	if _, err := s.confirmPassword(ctx, userID, password); err != nil {
		return err
	}
	if err := s.Repo.Users.SetTrustedDevice(ctx, userID, name, key); err != nil {
		return err
	}
	s.audit(ctx, userID, "TRUSTED_DEVICE_SET", c, map[string]string{"name": name})
	return nil
}

func (s *Service) RemoveTrustedDevice(ctx context.Context, userID uuid.UUID, c Client) error {
	if err := s.Repo.Users.RemoveTrustedDevice(ctx, userID); err != nil {
		return orNotFound(err, nil)
	}
	s.audit(ctx, userID, "TRUSTED_DEVICE_REMOVED", c, nil)
	return nil
}
