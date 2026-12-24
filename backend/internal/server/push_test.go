package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"sentinel-id/internal/services"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// fakeFCM faz o papel do Google: confere a conta de serviço e guarda os avisos.
type fakeFCM struct {
	*httptest.Server
	account string
	sent    chan body
	gone    atomic.Bool
	logins  atomic.Int32
}

var rsaKey = sync.OnceValue(func() *rsa.PrivateKey {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	return key
})

func newFakeFCM(t *testing.T) *fakeFCM {
	f := &fakeFCM{sent: make(chan body, 10)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		_, err := jwt.Parse(r.FormValue("assertion"), func(*jwt.Token) (any, error) { return &rsaKey().PublicKey, nil },
			jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer("conta@test"), jwt.WithAudience(f.URL+"/token"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.logins.Add(1)
		w.Write([]byte(`{"access_token":"acesso","expires_in":3600}`))
	})
	mux.HandleFunc("POST /v1/projects/teste/messages:send", func(w http.ResponseWriter, r *http.Request) {
		var m body
		json.NewDecoder(r.Body).Decode(&m)
		if r.Header.Get("Authorization") != "Bearer acesso" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.sent <- m["message"].(body)
		if f.gone.Load() {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":{"details":[{"errorCode":"UNREGISTERED"}]}}`))
		}
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	der, _ := x509.MarshalPKCS8PrivateKey(rsaKey())
	raw, _ := json.Marshal(body{
		"project_id": "teste", "client_email": "conta@test", "token_uri": f.URL + "/token",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	})
	f.account = string(raw)
	return f
}

func (e *env) wantPush(want bool) body {
	e.Helper()
	select {
	case m := <-e.fcm.sent:
		if !want {
			e.Fatalf("aviso inesperado: %v", m)
		}
		return m
	case <-time.After(map[bool]time.Duration{true: 5 * time.Second, false: 300 * time.Millisecond}[want]):
		if want {
			e.Fatal("nenhum aviso enviado")
		}
		return nil
	}
}

func TestAvisoNoCelular(t *testing.T) {
	e := setup(t)
	email, access, _ := e.user(0)
	prompt := func(email string) { e.want(200, "POST", "/api/auth/prompt/init", "", body{"email": email}) }
	register := func(status int, key ed25519.PrivateKey) {
		t.Helper()
		sig := ed25519.Sign(key, services.PushTokenMessage("aparelho-1"))
		e.want(status, "PUT", "/api/users/trusted-device/push-token", access, body{"token": "aparelho-1", "signature": base64.StdEncoding.EncodeToString(sig)})
	}
	_, stranger, _ := ed25519.GenerateKey(nil)

	register(403, stranger) // ainda sem celular de confiança
	key := e.trust(access)
	register(403, stranger)
	prompt(email)
	e.wantPush(false)

	register(204, key)
	prompt(email)
	m := e.wantPush(true)
	android := m["android"].(body)
	if m["token"] != "aparelho-1" || android["priority"] != "HIGH" || android["ttl"] != "120s" {
		t.Errorf("aviso errado: %v", m)
	}
	prompt("ninguem@test.com")
	e.wantPush(false)

	// O Firebase diz que o app foi desinstalado: o token é esquecido.
	e.fcm.gone.Store(true)
	prompt(email)
	e.wantPush(true)
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var left int
		e.db.QueryRow(context.Background(), `SELECT COUNT(push_token) FROM trusted_devices`).Scan(&left)
		if left == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("token morto não foi apagado")
		}
	}
	e.fcm.gone.Store(false)

	register(204, key)
	e.want(204, "POST", "/api/users/revoke-all", access, nil)
	prompt(email)
	e.wantPush(false)
	if n := e.fcm.logins.Load(); n != 1 {
		t.Errorf("%d logins no Google, esperado 1", n)
	}
}

func TestAvisoDeApp(t *testing.T) {
	e := setup(t)
	_, owner, _ := e.user(0)
	_, other, _ := e.user(1)
	app := e.want(201, "POST", "/api/applications", owner, body{"name": "Base", "redirect_uris": []string{"https://base.test/cb"}, "confidential": true})
	id, secret := app["client_id"].(string), app["client_secret"].(string)
	notify := func(status int, id, secret string, in body) {
		t.Helper()
		payload, _ := json.Marshal(in)
		req := httptest.NewRequest("POST", "/api/notify", bytes.NewReader(payload))
		req.SetBasicAuth(id, secret)
		if code, raw := e.raw(req); code != status {
			t.Fatalf("status %d, esperado %d: %s", code, status, raw)
		}
	}
	notice := body{"title": "Cofrin não respondeu", "body": "Tentei às 7h30 e às 7h35."}

	notify(401, id, "errado", notice)
	notify(401, "nao-existe", secret, notice)
	notify(400, id, secret, body{"title": "  "})
	notify(409, id, secret, notice) // o dono ainda não tem celular que recebe avisos
	e.wantPush(false)

	key := e.trust(owner)
	sig := ed25519.Sign(key, services.PushTokenMessage("aparelho-1"))
	e.want(204, "PUT", "/api/users/trusted-device/push-token", owner, body{"token": "aparelho-1", "signature": base64.StdEncoding.EncodeToString(sig)})
	notify(204, id, secret, notice)
	m := e.wantPush(true)
	n, android := m["notification"].(body), m["android"].(body)
	if m["token"] != "aparelho-1" || n["title"] != "Cofrin não respondeu" || android["notification"].(body)["channel_id"] != "notices" {
		t.Errorf("aviso errado: %v", m)
	}
	if _, replaces := android["notification"].(body)["tag"]; replaces {
		t.Error("aviso de app não deve substituir o anterior")
	}

	// Outra pessoa não consegue criar app para avisar o dono.
	e.want(403, "POST", "/api/applications", other, body{"name": "Spam", "redirect_uris": []string{"https://x.test/cb"}, "confidential": true})
}

func TestAvisoDeNovoAcesso(t *testing.T) {
	e := setup(t)
	email, access, _ := e.user(0) // o primeiro login: sem com o que comparar, não avisa
	key := e.trust(access)
	sig := ed25519.Sign(key, services.PushTokenMessage("aparelho-1"))
	e.want(204, "PUT", "/api/users/trusted-device/push-token", access, body{"token": "aparelho-1", "signature": base64.StdEncoding.EncodeToString(sig)})
	loginFrom := func(ua string) {
		t.Helper()
		payload, _ := json.Marshal(body{"email": email, "password": password})
		req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", ua)
		if code, raw := e.raw(req); code != 200 {
			t.Fatalf("login: %d %s", code, raw)
		}
	}
	e.login(email) // o mesmo aparelho de sempre
	e.wantPush(false)

	loginFrom("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0 Safari/537.36")
	m := e.wantPush(true)
	notice := m["notification"].(body)
	if notice["title"] != "Novo acesso à sua conta" || !strings.Contains(notice["body"].(string), "Chrome no Windows") {
		t.Errorf("aviso: %v", m)
	}
	loginFrom("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/131.0.1.2 Safari/537.36") // só atualizou o navegador
	e.wantPush(false)
}
