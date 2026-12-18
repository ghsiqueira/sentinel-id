// Package push envia avisos ao celular pelo Firebase Cloud Messaging (API HTTP v1).
package push

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const scope = "https://www.googleapis.com/auth/firebase.messaging"

// ErrUnregistered indica que o app foi desinstalado ou saiu da conta.
var ErrUnregistered = errors.New("aparelho não recebe mais avisos")

// Message é um aviso. Sem canal, é um pedido de login (canal login_requests, um substitui o outro).
type Message struct{ Token, Title, Body, Channel string }

type Sender struct {
	sendURL, tokenURL, email string
	key                      *rsa.PrivateKey

	mu      sync.Mutex
	access  string
	expires time.Time
}

// New lê o JSON da conta de serviço. Vazio devolve nil, que desliga os avisos.
func New(serviceAccount, baseURL string) (*Sender, error) {
	if serviceAccount == "" {
		return nil, nil
	}
	var account struct {
		ProjectID  string `json:"project_id"`
		Email      string `json:"client_email"`
		PrivateKey string `json:"private_key"`
		TokenURI   string `json:"token_uri"`
	}
	// O erro original pode citar trechos do conteúdo, que é secreto.
	if json.Unmarshal([]byte(serviceAccount), &account) != nil || account.ProjectID == "" || account.TokenURI == "" {
		return nil, errors.New("FIREBASE_SERVICE_ACCOUNT não é o JSON de uma conta de serviço")
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(account.PrivateKey))
	if err != nil {
		return nil, errors.New("FIREBASE_SERVICE_ACCOUNT tem uma chave privada inválida")
	}
	return &Sender{
		sendURL:  baseURL + "/v1/projects/" + url.PathEscape(account.ProjectID) + "/messages:send",
		tokenURL: account.TokenURI, email: account.Email, key: key,
	}, nil
}

var client = &http.Client{Timeout: 10 * time.Second}

func (s *Sender) accessToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().Before(s.expires) {
		return s.access, nil
	}
	now := time.Now()
	assertion, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": s.email, "scope": scope, "aud": s.tokenURL, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}).SignedString(s.key)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if status, detail, err := do(req, &out); err != nil {
		return "", err
	} else if status != http.StatusOK {
		return "", fmt.Errorf("google recusou a conta de serviço (%d): %s", status, detail)
	}
	s.access, s.expires = out.AccessToken, now.Add(time.Duration(out.ExpiresIn)*time.Second-time.Minute)
	return s.access, nil
}

// Send entrega um aviso de alta prioridade, descartado se não chegar dentro do ttl.
func (s *Sender) Send(ctx context.Context, m Message, ttl time.Duration) error {
	access, err := s.accessToken(ctx)
	if err != nil {
		return err
	}
	// O canal é criado pelo app; a tag faz um pedido de login novo substituir o anterior.
	android := map[string]string{"channel_id": "login_requests", "tag": "login"}
	if m.Channel != "" {
		android = map[string]string{"channel_id": m.Channel}
	}
	payload, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        m.Token,
		"notification": map[string]string{"title": m.Title, "body": m.Body},
		"android": map[string]any{
			"priority": "HIGH", "ttl": fmt.Sprintf("%ds", int(ttl.Seconds())), "notification": android,
		},
	}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.sendURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	status, detail, err := do(req, nil)
	switch {
	case err != nil:
		return err
	case status == http.StatusNotFound && strings.Contains(detail, "UNREGISTERED"):
		return ErrUnregistered
	case status != http.StatusOK:
		return fmt.Errorf("fcm respondeu %d: %s", status, detail)
	}
	return nil
}

func do(req *http.Request, out any) (status int, detail string, err error) {
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return 0, "", err
	}
	if resp.StatusCode == http.StatusOK && out != nil {
		return resp.StatusCode, "", json.Unmarshal(raw, out)
	}
	return resp.StatusCode, string(raw[:min(len(raw), 800)]), nil
}
