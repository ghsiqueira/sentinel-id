package alerts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestReportVaiParaOFarolinUmaVezPorHora(t *testing.T) {
	var mu sync.Mutex
	var got []map[string]string
	farolin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/errors" || r.Header.Get("Authorization") != "Bearer segredo" {
			t.Errorf("pedido inesperado: %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		got = append(got, body)
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
	}))
	defer farolin.Close()

	t.Setenv("FAROLIN_TOKEN", "")
	if Report("x", "GET /a") {
		t.Fatal("mandou sem segredo")
	}
	t.Setenv("FAROLIN_TOKEN", "segredo")
	t.Setenv("FAROLIN_URL", farolin.URL+"/")
	if !Report("pq: connection refused (dial 10.0.0.1)", "POST /api/auth/login") {
		t.Fatal("não mandou")
	}
	if Report("pq: connection refused (dial 10.0.0.2)", "POST /api/auth/login") {
		t.Fatal("o mesmo erro no mesmo lugar foi duas vezes")
	}
	wait.Wait()
	if len(got) != 1 || got[0]["app"] != "sentinel" || got[0]["where"] != "POST /api/auth/login" {
		t.Fatalf("recebido: %v", got)
	}
}
