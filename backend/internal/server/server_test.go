package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sentinel-id/internal/config"
	"sentinel-id/internal/database"
	"sentinel-id/internal/models"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"sentinel-id/internal/services"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const password = "Senha@123"

type env struct {
	*testing.T
	h     http.Handler
	db    *pgxpool.Pool
	mails chan body
	fcm   *fakeFCM
}

type body = map[string]any

// setup usa um schema próprio por teste, então nunca encosta em dados existentes.
func setup(t *testing.T) *env {
	dbURL, redisAddr := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_REDIS_ADDR")
	if dbURL == "" || redisAddr == "" {
		t.Skip("defina TEST_DATABASE_URL e TEST_REDIS_ADDR para os testes de integração")
	}
	ctx := context.Background()
	gin.SetMode(gin.TestMode)

	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(dbURL)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	for range 2 { // a segunda vez não pode refazer nada
		if err := database.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	rdb, err := database.ConnectRedis(ctx, "redis://"+redisAddr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rdb.Close() })
	clearLimits(t, rdb)

	mails := make(chan body, 10)
	brevo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m body
		json.NewDecoder(r.Body).Decode(&m)
		mails <- m
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(brevo.Close)

	fcm := newFakeFCM(t)
	h, err := New(config.Config{JWTSecret: "segredo-de-teste", IssuerURL: "https://id.test",
		BrevoURL: brevo.URL, BrevoAPIKey: "teste", MailFrom: "id@test.com",
		FCMURL: fcm.URL, FirebaseAccount: fcm.account}, db, rdb)
	if err != nil {
		t.Fatal(err)
	}
	return &env{t, h, db, mails, fcm}
}

func clearLimits(t *testing.T, rdb *redis.Client) {
	ctx := context.Background()
	iter := rdb.Scan(ctx, 0, "rl:*", 1000).Iterator()
	for iter.Next(ctx) {
		rdb.Del(ctx, iter.Val())
	}
	if iter.Err() != nil {
		t.Fatal(iter.Err())
	}
}

func (e *env) raw(req *http.Request) (int, []byte) {
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

func (e *env) call(method, path, token string, in any) (int, body) {
	payload, _ := json.Marshal(in)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	code, raw := e.raw(req)
	var out body
	json.Unmarshal(raw, &out)
	return code, out
}

func (e *env) want(status int, method, path, token string, in any) body {
	e.Helper()
	code, out := e.call(method, path, token, in)
	if code != status {
		e.Fatalf("%s %s: status %d, esperado %d (%v)", method, path, code, status, out)
	}
	return out
}

var cpfs = []string{"52998224725", "11144477735"}

func (e *env) user(n int) (email, access, refresh string) {
	e.Helper()
	email = fmt.Sprintf("user%d@test.com", n)
	e.want(201, "POST", "/api/auth/register", "", body{"full_name": "Pessoa Teste", "email": email, "cpf": cpfs[n], "password": password})
	out := e.login(email)
	return email, out["access_token"].(string), out["refresh_token"].(string)
}

func (e *env) login(email string) body {
	e.Helper()
	return e.want(200, "POST", "/api/auth/login", "", body{"email": email, "password": password})
}

func TestCadastroValidaNoServidor(t *testing.T) {
	e := setup(t)
	in := body{"full_name": "A", "email": "a@test.com", "cpf": "11111111111", "password": password}
	if out := e.want(400, "POST", "/api/auth/register", "", in); out["code"] != "invalid_cpf" {
		t.Error(out)
	}
	in["cpf"], in["password"] = cpfs[0], "123456"
	if out := e.want(400, "POST", "/api/auth/register", "", in); out["code"] != "weak_password" {
		t.Error(out)
	}
	in["password"] = password
	e.want(201, "POST", "/api/auth/register", "", in)
	in["email"], in["cpf"] = "A@TEST.com", cpfs[1]
	e.want(409, "POST", "/api/auth/register", "", in)
	e.login("A@test.com")
}

func TestRefreshRotacionaEDetectaReuso(t *testing.T) {
	e := setup(t)
	_, access, refresh := e.user(0)
	me := e.want(200, "GET", "/api/users/me", access, nil)
	if me["full_name"] != "Pessoa Teste" || me["email"] != "user0@test.com" {
		t.Errorf("perfil incompleto: %v", me)
	}

	out := e.want(200, "POST", "/api/auth/refresh", "", body{"refresh_token": refresh})
	renewed := out["access_token"].(string)
	e.want(200, "GET", "/api/users/me", renewed, nil)

	e.want(401, "POST", "/api/auth/refresh", "", body{"refresh_token": refresh})
	e.want(401, "GET", "/api/users/me", renewed, nil)
}

func TestLogoutEKillSwitch(t *testing.T) {
	e := setup(t)
	email, access, refresh := e.user(0)
	e.want(204, "POST", "/api/auth/logout", "", body{"refresh_token": refresh})
	e.want(401, "GET", "/api/users/me", access, nil)

	a, b := e.login(email)["access_token"].(string), e.login(email)["access_token"].(string)
	e.want(204, "POST", "/api/users/revoke-all", a, nil)
	e.want(401, "GET", "/api/users/me", a, nil)
	e.want(401, "GET", "/api/users/me", b, nil)
}

func TestLoginsSimultaneos(t *testing.T) {
	e := setup(t)
	email, _, _ := e.user(0)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if code, out := e.call("POST", "/api/auth/login", "", body{"email": email, "password": password}); code != 200 {
				t.Errorf("login simultâneo falhou: %d %v", code, out)
			}
		})
	}
	wg.Wait()
}

func TestUsuarioNaoRevogaSessaoDeOutro(t *testing.T) {
	e := setup(t)
	_, victim, _ := e.user(0)
	_, attacker, _ := e.user(1)
	req := httptest.NewRequest("GET", "/api/users/sessions", nil)
	req.Header.Set("Authorization", "Bearer "+victim)
	_, raw := e.raw(req)
	var sessions []struct {
		ID        string `json:"id"`
		IsCurrent bool   `json:"is_current"`
	}
	if err := json.Unmarshal(raw, &sessions); err != nil || len(sessions) != 1 || !sessions[0].IsCurrent {
		t.Fatalf("sessões: %s", raw)
	}
	e.want(404, "DELETE", "/api/users/sessions/"+sessions[0].ID, attacker, nil)
	e.want(200, "GET", "/api/users/me", victim, nil)
}

func TestLimiteDeTentativasIgnoraIPForjado(t *testing.T) {
	e := setup(t)
	email, _, _ := e.user(0)
	var code int
	for i := range 6 {
		payload := fmt.Sprintf(`{"email":%q,"password":"errada"}`, email)
		req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(payload))
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("8.8.8.%d", i))
		code, _ = e.raw(req)
	}
	if code != http.StatusTooManyRequests {
		t.Errorf("sexta tentativa: status %d, esperado 429", code)
	}
	var forged int
	e.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM audit_logs WHERE ip_address LIKE '8.8.8.%'`).Scan(&forged)
	if forged != 0 {
		t.Errorf("%d registros de auditoria com IP forjado", forged)
	}
}

func (e *env) trust(access string) ed25519.PrivateKey {
	e.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	in := body{"name": "Celular", "public_key": base64.StdEncoding.EncodeToString(pub), "password": "errada"}
	e.want(403, "PUT", "/api/users/trusted-device", access, in)
	in["password"] = password
	e.want(204, "PUT", "/api/users/trusted-device", access, in)
	return priv
}

func sign(key ed25519.PrivateKey, request body) body {
	msg := services.ApprovalMessage(uuid.MustParse(request["request_id"].(string)), request["challenge"].(string))
	return body{"signature": base64.StdEncoding.EncodeToString(ed25519.Sign(key, msg))}
}

func TestAprovacaoExigeODonoEAChaveDoCelular(t *testing.T) {
	e := setup(t)
	email, victim, _ := e.user(0)
	_, attacker, _ := e.user(1)
	key, attackerKey := e.trust(victim), e.trust(attacker)

	started := e.want(200, "POST", "/api/auth/prompt/init", "", body{"email": email})
	poll := body{"request_id": started["request_id"], "poll_token": started["poll_token"]}
	pending := e.want(200, "GET", "/api/users/login-requests/pending", victim, nil)
	path := "/api/users/login-requests/" + pending["request_id"].(string)

	e.want(404, "POST", path+"/approve", attacker, sign(attackerKey, pending))
	e.want(404, "POST", path+"/reject", attacker, nil)
	e.want(403, "POST", path+"/approve", victim, sign(attackerKey, pending))
	if out := e.want(200, "POST", "/api/auth/passwordless/poll", "", poll); out["status"] != "PENDING" {
		t.Error(out)
	}
	e.want(204, "POST", path+"/approve", victim, sign(key, pending))
	e.want(404, "POST", "/api/auth/passwordless/poll", "", body{"request_id": started["request_id"], "poll_token": "chute"})

	// Mesmo com consultas simultâneas, só uma recebe a sessão.
	var mu sync.Mutex
	var wg sync.WaitGroup
	var tokens []string
	for range 6 {
		wg.Go(func() {
			if _, out := e.call("POST", "/api/auth/passwordless/poll", "", poll); out["access_token"] != nil {
				mu.Lock()
				tokens = append(tokens, out["access_token"].(string))
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if len(tokens) != 1 {
		t.Fatalf("%d sessões criadas, esperada 1", len(tokens))
	}
	e.want(200, "GET", "/api/users/me", tokens[0], nil)
}

func TestNegarChegaAoNavegador(t *testing.T) {
	e := setup(t)
	email, access, _ := e.user(0)
	started := e.want(200, "POST", "/api/auth/prompt/init", "", body{"email": email})
	e.want(204, "POST", "/api/users/login-requests/"+started["request_id"].(string)+"/reject", access, nil)
	out := e.want(200, "POST", "/api/auth/passwordless/poll", "", body{"request_id": started["request_id"], "poll_token": started["poll_token"]})
	if out["status"] != "REJECTED" {
		t.Error(out)
	}
	e.want(204, "GET", "/api/users/login-requests/pending", access, nil)
}

func TestQRCode(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	key := e.trust(access)
	started := e.want(200, "POST", "/api/auth/qr/init", "", nil)
	request := e.want(200, "GET", "/api/users/login-requests/"+started["request_id"].(string), access, nil)
	e.want(204, "POST", "/api/users/login-requests/"+started["request_id"].(string)+"/approve", access, sign(key, request))
	out := e.want(200, "POST", "/api/auth/passwordless/poll", "", body{"request_id": started["request_id"], "poll_token": started["poll_token"]})
	e.want(200, "GET", "/api/users/me", out["access_token"].(string), nil)
}

func TestPromptNaoRevelaContas(t *testing.T) {
	e := setup(t)
	e.user(0)
	known := e.want(200, "POST", "/api/auth/prompt/init", "", body{"email": "user0@test.com"})
	unknown := e.want(200, "POST", "/api/auth/prompt/init", "", body{"email": "ninguem@test.com"})
	if len(known) != len(unknown) {
		t.Errorf("respostas distinguíveis: %v / %v", known, unknown)
	}
	// Um aviso sem dono não pode ser adotado por quem souber o id.
	_, attacker, _ := e.user(1)
	e.want(404, "GET", "/api/users/login-requests/"+unknown["request_id"].(string), attacker, nil)
}

func TestMFA(t *testing.T) {
	e := setup(t)
	email, access, _ := e.user(0)
	e.want(403, "POST", "/api/users/mfa/setup", access, body{"password": "errada"})
	secret := e.want(200, "POST", "/api/users/mfa/setup", access, body{"password": password})["secret"].(string)
	code := func(offset int64) string {
		c, _ := security.TOTPCode(secret, security.TOTPStep(time.Now())+offset)
		return c
	}
	first := code(-1)
	enabled := e.want(200, "POST", "/api/users/mfa/enable", access, body{"code": first})
	recovery := enabled["recovery_codes"].([]any)[0].(string)

	out := e.login(email)
	if out["access_token"] != nil || out["mfa_required"] != true {
		t.Fatalf("senha sozinha bastou: %v", out)
	}
	mfa := out["mfa_token"].(string)
	e.want(401, "GET", "/api/users/me", mfa, nil)
	e.want(403, "POST", "/api/auth/mfa/verify", "", body{"mfa_token": mfa, "code": first}) // replay
	pair := e.want(200, "POST", "/api/auth/mfa/verify", "", body{"mfa_token": mfa, "code": code(0)})
	e.want(200, "GET", "/api/users/me", pair["access_token"].(string), nil)

	e.want(200, "POST", "/api/auth/mfa/verify", "", body{"mfa_token": mfa, "code": recovery})
	e.want(403, "POST", "/api/auth/mfa/verify", "", body{"mfa_token": mfa, "code": recovery})

	e.want(204, "POST", "/api/users/mfa/disable", access, body{"password": password, "code": code(1)})
	if e.login(email)["access_token"] == nil {
		t.Error("MFA continuou ativo")
	}
}

func TestOpenIDConnect(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	const redirect = "https://app.test/callback"
	e.want(400, "POST", "/api/applications", access, body{"name": "X", "redirect_uris": []string{"javascript:alert(1)"}})
	app := e.want(201, "POST", "/api/applications", access, body{"name": "Loja", "redirect_uris": []string{redirect}, "confidential": true})

	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	authorize := body{
		"response_type": "code", "client_id": app["client_id"], "redirect_uri": redirect, "scope": "openid email",
		"state": "abc", "nonce": "n1", "code_challenge": base64.RawURLEncoding.EncodeToString(sum[:]),
		"code_challenge_method": "S256", "approved": true,
	}
	getCode := func() string {
		out := e.want(200, "POST", "/api/oauth/authorize", access, authorize)
		u, _ := url.Parse(out["redirect_to"].(string))
		if u.Host != "app.test" || u.Query().Get("state") != "abc" {
			t.Fatalf("retorno inesperado: %s", u)
		}
		return u.Query().Get("code")
	}
	exchange := func(code, verifier, secret string) (int, body) {
		form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "code_verifier": {verifier}}
		req := httptest.NewRequest("POST", "/api/oauth/token", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetBasicAuth(app["client_id"].(string), secret)
		status, raw := e.raw(req)
		var out body
		json.Unmarshal(raw, &out)
		return status, out
	}
	secret := app["client_secret"].(string)

	if status, _ := exchange(getCode(), verifier, "errado"); status != 401 {
		t.Errorf("client_secret errado: %d", status)
	}
	if status, _ := exchange(getCode(), strings.Repeat("x", 50), secret); status != 400 {
		t.Errorf("PKCE errado: %d", status)
	}
	code := getCode()
	status, tokens := exchange(code, verifier, secret)
	if status != 200 {
		t.Fatalf("troca falhou: %d %v", status, tokens)
	}
	if status, _ := exchange(code, verifier, secret); status != 400 {
		t.Errorf("código reutilizado: %d", status)
	}

	// Verifica o ID token como um terceiro faria: só com o JWKS público.
	jwks := e.want(200, "GET", "/.well-known/jwks.json", "", nil)["keys"].([]any)[0].(body)
	point := []byte{4}
	for _, axis := range []string{"x", "y"} {
		raw, _ := base64.RawURLEncoding.DecodeString(jwks[axis].(string))
		point = append(point, raw...)
	}
	claims := security.IDClaims{}
	_, err := jwt.ParseWithClaims(tokens["id_token"].(string), &claims, func(tok *jwt.Token) (any, error) {
		if tok.Header["kid"] != jwks["kid"] {
			return nil, fmt.Errorf("kid desconhecido")
		}
		return parsePoint(point)
	}, jwt.WithAudience(app["client_id"].(string)), jwt.WithIssuer("https://id.test"), jwt.WithValidMethods([]string{"ES256"}))
	if err != nil || claims.Nonce != "n1" || claims.Email != "user0@test.com" || claims.Name != "" {
		t.Errorf("ID token: %+v, %v", claims, err)
	}

	oauth := tokens["access_token"].(string)
	e.want(401, "GET", "/api/users/me", oauth, nil)
	if info := e.want(200, "GET", "/api/oauth/userinfo", oauth, nil); info["email"] != "user0@test.com" || info["name"] != nil {
		t.Errorf("userinfo: %v", info)
	}

	authorize["redirect_uri"] = "https://mal.test/"
	e.want(400, "POST", "/api/oauth/authorize", access, authorize)
	authorize["redirect_uri"], authorize["approved"] = redirect, false
	if out := e.want(200, "POST", "/api/oauth/authorize", access, authorize); !strings.Contains(out["redirect_to"].(string), "error=access_denied") {
		t.Error(out)
	}

	// Meus dados: em quais apps entrou e o pacote para baixar, só da própria pessoa.
	get := func(path, token string) (int, []byte, http.Header) {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes(), rec.Header()
	}
	var uses []map[string]any
	if status, raw, _ := get("/api/users/apps", access); status != 200 || json.Unmarshal(raw, &uses) != nil ||
		len(uses) != 1 || uses[0]["app"] != "Loja" || uses[0]["logins"] != float64(3) || uses[0]["location"] == "" {
		t.Errorf("apps: %d %s", status, raw)
	}
	_, other, _ := e.user(1)
	if _, raw, _ := get("/api/users/apps", other); string(raw) != "[]" {
		t.Errorf("apps de outra pessoa: %s", raw)
	}
	status, raw, header := get("/api/users/export", access)
	var data map[string]any
	if status != 200 || json.Unmarshal(raw, &data) != nil || !strings.Contains(header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("export: %d %s", status, raw)
	}
	if data["profile"].(map[string]any)["email"] != "user0@test.com" || len(data["apps"].([]any)) != 1 ||
		len(data["history"].([]any)) < 5 || len(data["applications_you_own"].([]any)) != 1 {
		t.Errorf("export incompleto: %s", raw)
	}
	for _, secret := range []string{"argon2", "password_hash", "PasswordHash", "TOTPSecret", secret} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("export vazou %q", secret)
		}
	}

	e.want(204, "POST", "/api/users/revoke-all", access, nil)
	e.want(401, "GET", "/api/oauth/userinfo", oauth, nil)
}

func TestMigraBancoAntigo(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, err := e.db.Exec(ctx, `
		DROP TABLE connect_requests, passkeys, passkey_ceremonies, password_resets, authorization_codes, applications, recovery_codes, login_requests, trusted_devices, sessions, audit_logs, users, schema_migrations;
		CREATE TABLE users (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), full_name VARCHAR(255) NOT NULL, email VARCHAR(255) UNIQUE NOT NULL,
			cpf VARCHAR(14) UNIQUE NOT NULL, password_hash VARCHAR(255) NOT NULL, mfa_enabled BOOLEAN DEFAULT FALSE, role VARCHAR(50) DEFAULT 'user',
			trusted_device_id VARCHAR(255), created_at TIMESTAMPTZ DEFAULT NOW(), updated_at TIMESTAMPTZ DEFAULT NOW());
		CREATE TABLE sessions (id UUID PRIMARY KEY, user_id UUID REFERENCES users(id), token TEXT, refresh_token TEXT);
		CREATE TABLE audit_logs (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID REFERENCES users(id), action VARCHAR(50),
			ip_address VARCHAR(45), user_agent TEXT, details JSONB, created_at TIMESTAMP DEFAULT NOW());
		CREATE TABLE login_requests (id UUID PRIMARY KEY, user_id UUID REFERENCES users(id));`)
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := security.HashPassword(password)
	if _, err := e.db.Exec(ctx, `INSERT INTO users (full_name, email, cpf, password_hash) VALUES ('Antigo', 'Antigo@Test.com', '1', $1)`, hash); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, e.db); err != nil {
		t.Fatal(err)
	}
	e.login("antigo@test.com")
}

func TestConectarAppComUmClique(t *testing.T) {
	e := setup(t)
	_, owner, _ := e.user(0)
	_, other, _ := e.user(1)
	e.want(201, "POST", "/api/applications", owner, body{"name": "Cofrin", "redirect_uris": []string{"https://cofrin.test/cb"}})
	// Quem não é o dono não cadastra nem aprova nada.
	if out := e.want(200, "GET", "/api/applications/access", other, nil); out["can_manage"] != false {
		t.Fatal("outra pessoa pode cadastrar aplicações")
	}
	e.want(403, "POST", "/api/applications", other, body{"name": "X", "redirect_uris": []string{"https://x.test/cb"}})

	e.want(400, "POST", "/api/connect", "", body{"name": "Mau", "redirect_uris": []string{"javascript:alert(1)"}})
	start := e.want(201, "POST", "/api/connect", "", body{"name": "Base", "description": "Painel", "redirect_uris": []string{"https://base.test/cb"}, "confidential": true})
	code, request := start["code"].(string), start["request"].(string)
	if !strings.HasSuffix(start["approve_url"].(string), "/connect?code="+code) {
		t.Fatal(start["approve_url"])
	}
	if out := e.want(200, "POST", "/api/connect/poll", "", body{"request": request}); out["status"] != "pending" {
		t.Fatal(out)
	}
	e.want(403, "GET", "/api/connect/"+code, other, nil)
	e.want(403, "POST", "/api/connect/"+code, other, body{"approved": true})
	e.want(401, "POST", "/api/connect/"+code, "", body{"approved": true})
	info := e.want(200, "GET", "/api/connect/"+code, owner, nil)
	if info["name"] != "Base" || info["redirect_hosts"].([]any)[0] != "base.test" {
		t.Fatal(info)
	}
	e.want(204, "POST", "/api/connect/"+code, owner, body{"approved": true})
	e.want(404, "POST", "/api/connect/"+code, owner, body{"approved": true}) // não cria duas
	e.want(404, "POST", "/api/connect/poll", "", body{"request": "chute"})

	got := e.want(200, "POST", "/api/connect/poll", "", body{"request": request})
	if got["status"] != "approved" || got["client_secret"] == nil || !strings.HasPrefix(got["client_id"].(string), "sid_") {
		t.Fatal(got)
	}
	e.want(404, "POST", "/api/connect/poll", "", body{"request": request}) // a chave sai uma vez só

	// A aplicação fica no nome do dono, e o segredo entregue é o que vale no login.
	var n int
	e.db.QueryRow(context.Background(), `SELECT count(*) FROM applications WHERE client_id = $1 AND client_secret_hash = $2`,
		got["client_id"], security.Hash(got["client_secret"].(string))).Scan(&n)
	var mine int
	e.db.QueryRow(context.Background(), `SELECT count(*) FROM applications a JOIN users u ON u.id = a.owner_id WHERE u.email = 'user0@test.com'`).Scan(&mine)
	if mine != 2 {
		t.Fatal("aplicações do dono:", mine)
	}
	if n != 1 {
		t.Fatal("o segredo entregue não é o guardado")
	}

	// Recusado: o projeto fica sabendo e nada é criado.
	denied := e.want(201, "POST", "/api/connect", "", body{"name": "Outro", "redirect_uris": []string{"https://o.test/cb"}})
	e.want(204, "POST", "/api/connect/"+denied["code"].(string), owner, body{"approved": false})
	e.want(403, "POST", "/api/connect/poll", "", body{"request": denied["request"]})
}

func TestGuardSeAtualizaPeloApp(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	e.want(401, "GET", "/api/guard/latest", "", nil)
	if code, _ := e.call("GET", "/api/guard/latest", access, nil); code != 204 {
		t.Fatalf("sem versão: %d", code)
	}
	repo := &repositories.GuardRepository{DB: e.db}
	ctx := context.Background()
	for _, code := range []int{5, 6} {
		if err := repo.Publish(ctx, models.GuardRelease{Code: code, Version: "1.5.0", Notes: "Novidades", SHA256: "abc", Size: 3}, []byte("apk")); err != nil {
			t.Fatal(err)
		}
	}
	if out := e.want(200, "GET", "/api/guard/latest", access, nil); out["code"] != float64(6) || out["sha256"] != "abc" || out["apk"] != nil {
		t.Errorf("latest: %v", out)
	}
	req := httptest.NewRequest("GET", "/api/guard/6/apk", nil)
	req.Header.Set("Authorization", "Bearer "+access)
	if code, raw := e.raw(req); code != 200 || string(raw) != "apk" {
		t.Errorf("apk: %d %q", code, raw)
	}
	e.want(404, "GET", "/api/guard/5/apk", access, nil) // a antiga sai quando a nova entra
}
