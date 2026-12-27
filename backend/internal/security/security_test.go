package security

import (
	"encoding/base32"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTOTPVetoresDaRFC6238(t *testing.T) {
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	for unix, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 20000000000: "353130"} {
		got, err := TOTPCode(secret, TOTPStep(time.Unix(unix, 0)))
		if err != nil || got != want {
			t.Errorf("t=%d: got %s (%v), want %s", unix, got, err, want)
		}
	}
}

func TestCPF(t *testing.T) {
	for cpf, want := range map[string]bool{
		"529.982.247-25": true, "52998224725": true, "52998224724": false, "11111111111": false, "123": false, "": false,
	} {
		if IsCPFValid(cpf) != want {
			t.Errorf("IsCPFValid(%q) != %v", cpf, want)
		}
	}
}

func TestSenha(t *testing.T) {
	hash, err := HashPassword("Senha@123")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := VerifyPassword("Senha@123", hash); !ok {
		t.Error("senha correta recusada")
	}
	if ok, _ := VerifyPassword("senha@123", hash); ok {
		t.Error("senha errada aceita")
	}
	if IsPasswordStrong("123456") || !IsPasswordStrong("Senha@123") {
		t.Error("regra de força incorreta")
	}
	// Letra com acento é letra, não símbolo (o site e o Guard seguem a mesma regra).
	if IsPasswordStrong("Coração2026") || !IsPasswordStrong("Coração@2026") || !IsPasswordStrong("Ébano@123") {
		t.Error("regra de acentos incorreta")
	}
}

func TestBoxPrendeOSegredoAoContexto(t *testing.T) {
	box, err := NewBox("segredo")
	if err != nil {
		t.Fatal(err)
	}
	sealed := box.Seal("totp", "usuario-a")
	if got, err := box.Open(sealed, "usuario-a"); err != nil || got != "totp" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := box.Open(sealed, "usuario-b"); err == nil {
		t.Error("abriu com o contexto de outro usuário")
	}
}

func TestTiposDeTokenNaoSeMisturam(t *testing.T) {
	key, err := SigningKey("segredo")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := SigningKey("segredo"); !again.Equal(key) {
		t.Fatal("a chave não sobreviveu ao reinício")
	}
	if other, _ := SigningKey("outro"); other.Equal(key) {
		t.Fatal("segredos diferentes geraram a mesma chave")
	}
	tokens, err := NewTokens("segredo", "https://id.test", key)
	if err != nil {
		t.Fatal(err)
	}
	user, session := uuid.New(), uuid.New()
	access, _ := tokens.Access(user, session)
	mfa, _ := tokens.MFA(user)
	oauth, _ := tokens.OAuthAccess(user, session, "app", "openid")
	id, _ := tokens.ID(user, "app", "", "", "")

	if u, s, err := tokens.ParseAccess(access); err != nil || u != user || s != session {
		t.Errorf("token de acesso válido recusado: %v", err)
	}
	for name, raw := range map[string]string{"mfa": mfa, "oauth": oauth, "id": id} {
		if _, _, err := tokens.ParseAccess(raw); err == nil {
			t.Errorf("token %s aceito como token de acesso", name)
		}
	}
	if _, _, _, err := tokens.ParseOAuth(id); err == nil {
		t.Error("ID token aceito como access token OAuth")
	}
	if _, err := tokens.ParseMFA(access); err == nil {
		t.Error("token de acesso aceito como comprovante de MFA")
	}
}
