package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// myApps devolve a lista de /users/apps.
func (e *env) myApps(token string) (out []body) {
	e.Helper()
	req := httptest.NewRequest("GET", "/api/users/apps", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if code, raw := e.raw(req); code != 200 || json.Unmarshal(raw, &out) != nil {
		e.Fatalf("apps: %d %s", code, raw)
	}
	return out
}

func TestDesconectarApp(t *testing.T) {
	e := setup(t)
	email, access, _ := e.user(0)
	_, other, _ := e.user(1)

	got := make(chan string, 10)
	var answer atomic.Int32
	answer.Store(http.StatusNoContent)
	shop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/auth/backchannel-logout" {
			t.Errorf("aviso no lugar errado: %s %s", r.Method, r.URL.Path)
		}
		got <- r.PostFormValue("logout_token")
		w.WriteHeader(int(answer.Load()))
	}))
	defer shop.Close()
	redirect := shop.URL + "/api/auth/callback"
	app := e.want(201, "POST", "/api/applications", access, body{"name": "Loja", "redirect_uris": []string{redirect}, "confidential": true})
	signIn := func(token string) {
		t.Helper()
		e.want(200, "POST", "/api/oauth/authorize", token, body{
			"response_type": "code", "client_id": app["client_id"], "redirect_uri": redirect, "scope": "openid",
			"code_challenge": strings.Repeat("a", 43), "code_challenge_method": "S256", "approved": true})
	}
	connected := func(token string) bool {
		t.Helper()
		uses := e.myApps(token)
		return len(uses) == 1 && uses[0]["connected"] == true
	}
	path := "/api/users/apps/" + app["id"].(string)

	signIn(access)
	if use := e.myApps(access)[0]; use["app_id"] != app["id"] || use["url"] != shop.URL || use["connected"] != true || use["client_id"] != nil {
		t.Errorf("app conectado: %v", use)
	}
	e.want(404, "DELETE", path, other, nil) // quem não entrou não tem o que desconectar
	e.want(404, "DELETE", "/api/users/apps/x", access, nil)

	// O app que falha não some da lista: a pessoa continua dentro dele.
	answer.Store(http.StatusInternalServerError)
	if out := e.want(502, "DELETE", path, access, nil); out["code"] != "app_unavailable" {
		t.Error(out)
	}
	answer.Store(http.StatusNotFound)
	if out := e.want(502, "DELETE", path, access, nil); out["code"] != "logout_unsupported" {
		t.Error(out)
	}
	if !connected(access) {
		t.Error("sumiu da lista sem ter desconectado")
	}
	<-got
	<-got

	answer.Store(http.StatusNoContent)
	e.want(204, "DELETE", path, access, nil)
	if connected(access) {
		t.Error("ainda aparece conectado")
	}
	e.want(404, "DELETE", path, access, nil)

	// O aviso é conferido só com a chave pública e diz quem saiu, de qual app.
	jwks := e.want(200, "GET", "/.well-known/jwks.json", "", nil)["keys"].([]any)[0].(body)
	point := []byte{4}
	for _, axis := range []string{"x", "y"} {
		raw, _ := base64.RawURLEncoding.DecodeString(jwks[axis].(string))
		point = append(point, raw...)
	}
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(<-got, claims, func(*jwt.Token) (any, error) { return parsePoint(point) },
		jwt.WithAudience(app["client_id"].(string)), jwt.WithIssuer("https://id.test"), jwt.WithExpirationRequired())
	me := e.want(200, "GET", "/api/users/me", access, nil)["id"]
	events, _ := claims["events"].(map[string]any)
	if err != nil || token.Header["typ"] != "logout+jwt" || claims["sub"] != me || claims["nonce"] != nil ||
		events["http://schemas.openid.net/event/backchannel-logout"] == nil {
		t.Errorf("aviso: %v %v", claims, err)
	}

	// Entrar de novo reconecta. O registro antigo, sem app_id, vale pelo nome.
	signIn(access)
	if _, err := e.db.Exec(t.Context(), `UPDATE audit_logs SET details = details - 'app_id' WHERE action = 'APP_AUTHORIZED'`); err != nil {
		t.Fatal(err)
	}
	if !connected(access) {
		t.Error("registro antigo não aparece conectado")
	}

	// Sair de tudo avisa os apps da pessoa, e só os dela.
	signIn(other)
	e.want(204, "POST", "/api/users/revoke-all", access, nil)
	select {
	case <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("a saída geral não avisou o app")
	}
	access = e.login(email)["access_token"].(string)
	for range 50 {
		if !connected(access) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if connected(access) || !connected(other) {
		t.Error("a saída geral desconectou errado")
	}

	// Aplicação excluída fica no histórico, mas não como conectada.
	signIn(access)
	e.want(204, "DELETE", "/api/applications/"+app["id"].(string), access, nil)
	for _, use := range e.myApps(access) {
		if use["connected"] == true {
			t.Errorf("app excluído conectado: %v", use)
		}
	}
}
