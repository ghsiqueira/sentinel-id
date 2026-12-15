package server

import (
	"context"
	"regexp"
	"testing"
	"time"
)

var resetLink = regexp.MustCompile(`https://id\.test/reset-password#token=([\w-]+)`)

func (e *env) resetToken(email string) string {
	e.Helper()
	e.want(202, "POST", "/api/auth/password/forgot", "", body{"email": email})
	select {
	case m := <-e.mails:
		if to := m["to"].([]any)[0].(body)["email"]; to != "user0@test.com" {
			e.Fatalf("destinatário errado: %v", to)
		}
		found := resetLink.FindStringSubmatch(m["textContent"].(string))
		if found == nil {
			e.Fatalf("e-mail sem link: %v", m)
		}
		return found[1]
	case <-time.After(5 * time.Second):
		e.Fatal("nenhum e-mail enviado")
		return ""
	}
}

func TestRecuperacaoDeSenha(t *testing.T) {
	e := setup(t)
	email, access, refresh := e.user(0)
	const changed = "Outra@456"

	replaced := e.resetToken(email)
	token := e.resetToken("USER0@test.com")
	reset := func(status int, token, password string) body {
		t.Helper()
		return e.want(status, "POST", "/api/auth/password/reset", "", body{"token": token, "password": password})
	}

	if out := reset(400, replaced, changed); out["code"] != "invalid_reset_token" {
		t.Error("link substituído ainda vale", out)
	}
	if out := reset(400, token, "123456"); out["code"] != "weak_password" {
		t.Error(out)
	}
	e.want(200, "GET", "/api/users/me", access, nil)

	reset(204, token, changed) // a senha fraca não pode ter gasto o link
	reset(400, token, changed)
	e.want(401, "GET", "/api/users/me", access, nil)
	e.want(401, "POST", "/api/auth/refresh", "", body{"refresh_token": refresh})
	e.want(401, "POST", "/api/auth/login", "", body{"email": email, "password": password})
	e.want(200, "POST", "/api/auth/login", "", body{"email": email, "password": changed})
}

func TestRecuperacaoExpiradaInexistenteELimitada(t *testing.T) {
	e := setup(t)
	email, _, _ := e.user(0)
	token := e.resetToken(email)
	if _, err := e.db.Exec(context.Background(), `UPDATE password_resets SET expires_at = NOW() - INTERVAL '1 second'`); err != nil {
		t.Fatal(err)
	}
	e.want(400, "POST", "/api/auth/password/reset", "", body{"token": token, "password": "Outra@456"})

	for range 3 {
		e.want(202, "POST", "/api/auth/password/forgot", "", body{"email": "ninguem@test.com"})
	}
	e.want(429, "POST", "/api/auth/password/forgot", "", body{"email": "ninguem@test.com"})
	select {
	case m := <-e.mails:
		t.Errorf("e-mail enviado para conta inexistente: %v", m)
	case <-time.After(300 * time.Millisecond):
	}
}
