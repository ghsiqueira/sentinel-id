package services

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"sentinel-id/internal/mail"
	"sentinel-id/internal/models"
	"sentinel-id/internal/push"
	"sentinel-id/internal/ratelimit"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

const SessionTTL = 7 * 24 * time.Hour

type Service struct {
	Repo     *repositories.Repositories
	Tokens   *security.Tokens
	Box      *security.Box
	Limiter  *ratelimit.Limiter
	GeoIP    bool
	Mailer   *mail.Mailer
	WebURL   string
	Push     *push.Sender       // nil desliga os avisos
	WebAuthn *webauthn.WebAuthn // nil desliga as passkeys
}

// Client identifica quem fez a requisição.
type Client struct{ IP, UserAgent string }

// Error é uma falha esperada, com mensagem que pode ser mostrada ao usuário.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(status int, code, message string) error { return &Error{status, code, message} }

var (
	errCredentials = fail(http.StatusUnauthorized, "invalid_credentials", "E-mail ou senha incorretos")
	errTooMany     = fail(http.StatusTooManyRequests, "rate_limited", "Muitas tentativas. Aguarde alguns minutos e tente de novo")
	errSession     = fail(http.StatusUnauthorized, "session_expired", "Sessão expirada ou revogada")
)

// orNotFound troca ErrNotFound pelo erro dado e preserva falhas reais (banco fora, etc.).
func orNotFound(err, replacement error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return replacement
	}
	return err
}

func (s *Service) limit(ctx context.Context, key string, max int, window time.Duration) error {
	ok, err := s.Limiter.Allow(ctx, key, max, window)
	if err != nil {
		return err // sem Redis, a autenticação falha fechada
	}
	if !ok {
		return errTooMany
	}
	return nil
}

func (s *Service) audit(ctx context.Context, userID uuid.UUID, action string, c Client, details map[string]string) {
	if details == nil {
		details = map[string]string{}
	}
	raw, _ := json.Marshal(details)
	err := s.Repo.Audit.Create(context.WithoutCancel(ctx), models.AuditLog{
		ID: uuid.New(), UserID: userID, Action: action, IPAddress: c.IP, UserAgent: c.UserAgent, Details: string(raw),
	})
	if err != nil {
		log.Printf("auditoria não gravada (%s): %v", action, err)
	}
}

var geoClient = &http.Client{Timeout: 2 * time.Second}

// locate nunca falha: a localização é só informativa.
func (s *Service) locate(ctx context.Context, ip string) string {
	const unknown = "Localização desconhecida"
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return unknown
	}
	if addr = addr.Unmap(); addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() {
		return "Rede local"
	}
	if !s.GeoIP {
		return unknown
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://ipwho.is/"+url.PathEscape(addr.String())+"?fields=success,city,region_code,country_code", nil)
	if err != nil {
		return unknown
	}
	resp, err := geoClient.Do(req)
	if err != nil {
		return unknown
	}
	defer resp.Body.Close()
	var geo struct {
		Success bool   `json:"success"`
		City    string `json:"city"`
		Region  string `json:"region_code"`
		Country string `json:"country_code"`
	}
	if json.NewDecoder(resp.Body).Decode(&geo) != nil || !geo.Success || geo.City == "" {
		return unknown
	}
	return geo.City + ", " + geo.Region + " - " + geo.Country
}
