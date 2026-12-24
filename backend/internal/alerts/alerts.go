// Package alerts é o vigia de erros: um erro interno vai para o Farolin, que avisa no celular do dono.
//
// Usa o segredo FAROLIN_TOKEN (o mesmo que o Farolin usa com os outros apps). Sem ele, não manda nada.
// O mesmo erro no mesmo lugar vai no máximo uma vez por hora; o Farolin ainda junta por dia.
package alerts

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	mu     sync.Mutex
	sent   = map[string]time.Time{}
	client = &http.Client{Timeout: 2 * time.Minute} // o Farolin pode estar dormindo
	wait   sync.WaitGroup
)

// Report avisa o Farolin em segundo plano e devolve se mandou.
func Report(err, where string) bool {
	token := strings.TrimSpace(os.Getenv("FAROLIN_TOKEN"))
	if token == "" {
		return false
	}
	key := where + "|" + firstWord(err)
	mu.Lock()
	if time.Since(sent[key]) < time.Hour {
		mu.Unlock()
		return false
	}
	sent[key] = time.Now()
	mu.Unlock()
	if len(err) > 400 {
		err = err[:400]
	}
	url := strings.TrimRight(envOr("FAROLIN_URL", "https://farolin.onrender.com"), "/") + "/api/errors"
	body, _ := json.Marshal(map[string]string{"app": "sentinel", "error": err, "where": where})
	wait.Add(1)
	go func() {
		defer wait.Done()
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, e := client.Do(req)
		if e != nil {
			log.Printf("não avisei o Farolin: %v", e)
			return
		}
		resp.Body.Close()
	}()
	return true
}

func firstWord(s string) string {
	if i := strings.IndexAny(s, ":("); i > 0 {
		return s[:i]
	}
	return s
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
