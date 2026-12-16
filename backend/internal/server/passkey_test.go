package server

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
)

const (
	userPresent  = 0x01
	userVerified = 0x04
	withKey      = 0x40
)

var b64 = base64.RawURLEncoding

// authenticator imita o aparelho que guarda a passkey.
type authenticator struct {
	*testing.T
	key    *ecdsa.PrivateKey
	id     []byte
	user   string
	origin string
	flags  byte
	count  uint32
}

func newAuthenticator(t *testing.T) *authenticator {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	rand.Read(id)
	return &authenticator{T: t, key: key, id: id, origin: "https://id.test", flags: userPresent | userVerified}
}

func (a *authenticator) cbor(v any) []byte {
	raw, err := webauthncbor.Marshal(v)
	if err != nil {
		a.Fatal(err)
	}
	return raw
}

func (a *authenticator) clientData(kind string, options body) []byte {
	raw, _ := json.Marshal(body{"type": kind, "challenge": options["challenge"], "origin": a.origin, "crossOrigin": false})
	return raw
}

func (a *authenticator) authData(flags byte) []byte {
	a.count++
	rp := sha256.Sum256([]byte("id.test"))
	return binary.BigEndian.AppendUint32(append(rp[:], flags), a.count)
}

func (a *authenticator) response(fields body) body {
	id := b64.EncodeToString(a.id)
	return body{"id": id, "rawId": id, "type": "public-key", "clientExtensionResults": body{}, "response": fields}
}

func (a *authenticator) create(options body) body {
	a.user = options["user"].(body)["id"].(string)
	point, err := a.key.PublicKey.Bytes() // 0x04 || X || Y
	if err != nil {
		a.Fatal(err)
	}
	data := append(a.authData(a.flags|withKey), make([]byte, 16)...)
	data = append(binary.BigEndian.AppendUint16(data, uint16(len(a.id))), a.id...)
	data = append(data, a.cbor(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})...)
	return a.response(body{
		"clientDataJSON":    b64.EncodeToString(a.clientData("webauthn.create", options)),
		"attestationObject": b64.EncodeToString(a.cbor(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": data})),
	})
}

func (a *authenticator) sign(options body) body {
	client, data := a.clientData("webauthn.get", options), a.authData(a.flags)
	clientHash := sha256.Sum256(client)
	digest := sha256.Sum256(append(bytes.Clone(data), clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.Fatal(err)
	}
	return a.response(body{
		"clientDataJSON": b64.EncodeToString(client), "authenticatorData": b64.EncodeToString(data),
		"signature": b64.EncodeToString(signature), "userHandle": a.user,
	})
}

// addPasskey cadastra e devolve a resposta usada, para testar a repetição.
func (e *env) addPasskey(status int, access string, a *authenticator) body {
	e.Helper()
	start := e.want(200, "POST", "/api/users/passkeys/init", access, body{"password": password})
	in := body{"ceremony_id": start["ceremony_id"], "name": "Notebook", "credential": a.create(start["options"].(body))}
	e.want(status, "POST", "/api/users/passkeys", access, in)
	return in
}

func (e *env) passkeyLogin(status int, a *authenticator) (in, out body) {
	e.Helper()
	start := e.want(200, "POST", "/api/auth/passkey/init", "", nil)
	in = body{"ceremony_id": start["ceremony_id"], "credential": a.sign(start["options"].(body))}
	return in, e.want(status, "POST", "/api/auth/passkey/login", "", in)
}

func (e *env) passkeys(access string) []body {
	e.Helper()
	req := httptest.NewRequest("GET", "/api/users/passkeys", nil)
	req.Header.Set("Authorization", "Bearer "+access)
	code, raw := e.raw(req)
	var list []body
	if err := json.Unmarshal(raw, &list); code != 200 || err != nil || list == nil {
		e.Fatalf("listagem: %d %s", code, raw)
	}
	return list
}

func TestPasskeyCadastraEntraERemove(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	_, other, _ := e.user(1)
	a := newAuthenticator(t)

	if len(e.passkeys(access)) != 0 {
		t.Error("conta nova já tem passkey")
	}
	e.want(403, "POST", "/api/users/passkeys/init", access, body{"password": "Errada@123"})
	e.want(401, "POST", "/api/users/passkeys/init", "", body{"password": password})
	e.addPasskey(204, access, a)

	_, out := e.passkeyLogin(200, a)
	me := e.want(200, "GET", "/api/users/me", out["access_token"].(string), nil)
	if me["email"] != "user0@test.com" {
		t.Error("entrou na conta errada", me)
	}

	list := e.passkeys(access)
	if len(list) != 1 || list[0]["name"] != "Notebook" || list[0]["last_used_at"] == nil || len(list[0]) != 4 {
		t.Fatal("lista inesperada", list)
	}
	path := "/api/users/passkeys/" + list[0]["id"].(string)
	e.want(404, "DELETE", path, other, nil)
	e.want(204, "DELETE", path, access, nil)
	e.want(404, "DELETE", path, access, nil)
	e.passkeyLogin(401, a)
}

func TestPasskeyRecusaFraudes(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	_, other, _ := e.user(1)
	a := newAuthenticator(t)

	a.origin = "https://id.test.mal.com"
	e.addPasskey(400, access, a)
	a.origin, a.flags = "https://id.test", userPresent // sem biometria nem PIN
	e.addPasskey(400, access, a)
	a.flags |= userVerified

	start := e.want(200, "POST", "/api/users/passkeys/init", access, body{"password": password})
	e.want(400, "POST", "/api/users/passkeys", other, body{
		"ceremony_id": start["ceremony_id"], "name": "x", "credential": a.create(start["options"].(body))})

	used := e.addPasskey(204, access, a)
	e.want(400, "POST", "/api/users/passkeys", access, used)
	e.addPasskey(400, other, a) // a mesma passkey em outra conta
	a.user = b64.EncodeToString(e.userID("user0@test.com"))

	in, _ := e.passkeyLogin(200, a)
	e.want(400, "POST", "/api/auth/passkey/login", "", in)

	fake := newAuthenticator(t)
	fake.id, fake.user, fake.count = a.id, a.user, 100
	e.passkeyLogin(401, fake)

	a.origin = "https://id.test.mal.com"
	e.passkeyLogin(401, a)
	a.origin, a.flags = "https://id.test", userPresent
	e.passkeyLogin(401, a)
	a.flags |= userVerified
	a.user = b64.EncodeToString(e.userID("user1@test.com"))
	e.passkeyLogin(401, a)
	a.user = b64.EncodeToString(e.userID("user0@test.com"))
	e.passkeyLogin(200, a)

	a.count = 0 // cópia antiga da chave
	e.passkeyLogin(401, a)

	e.want(400, "POST", "/api/auth/passkey/login", "", body{"ceremony_id": in["ceremony_id"]})
}

func TestPasskeyExpiraEELimitada(t *testing.T) {
	e := setup(t)
	_, access, _ := e.user(0)
	a := newAuthenticator(t)
	e.addPasskey(204, access, a)

	start := e.want(200, "POST", "/api/auth/passkey/init", "", nil)
	if _, err := e.db.Exec(t.Context(), `UPDATE passkey_ceremonies SET expires_at = NOW() - INTERVAL '1 second'`); err != nil {
		t.Fatal(err)
	}
	out := e.want(400, "POST", "/api/auth/passkey/login", "", body{"ceremony_id": start["ceremony_id"], "credential": a.sign(start["options"].(body))})
	if out["code"] != "passkey_expired" {
		t.Error(out)
	}
	for range 29 {
		e.want(200, "POST", "/api/auth/passkey/init", "", nil)
	}
	e.want(429, "POST", "/api/auth/passkey/init", "", nil)
}

func (e *env) userID(email string) []byte {
	e.Helper()
	var id [16]byte
	if err := e.db.QueryRow(e.Context(), `SELECT id FROM users WHERE email = $1`, email).Scan(&id); err != nil {
		e.Fatal(err)
	}
	return id[:]
}
