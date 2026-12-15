package services

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"testing"

	"github.com/google/uuid"
)

// O mesmo vetor está em sentinel_guard/test/device_key_test.dart: se um dos
// lados mudar a mensagem assinada, o teste dele quebra.
func TestVetorDeAssinaturaCompartilhadoComOApp(t *testing.T) {
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))
	msg := ApprovalMessage(uuid.MustParse("00000000-0000-4000-8000-000000000001"), "desafio")
	const want = "eAOnj/fUEDBhRQDafBEJL7iOeyCp/6PynLdAWPfybIpF91vfLiIeyLkeksMkhiC9xCODlo1eMfIL0g5ZoXinAQ=="
	if got := base64.StdEncoding.EncodeToString(ed25519.Sign(key, msg)); got != want {
		t.Errorf("got %s", got)
	}
}
