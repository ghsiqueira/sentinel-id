package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSiteNaMesmaOrigem(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>site</p>"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "a.js"), []byte("js()"), 0o644)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.NoRoute(web(dir))

	for _, c := range []struct {
		method, path string
		status       int
		content      string
	}{
		{"GET", "/", 200, "site"},
		{"GET", "/reset-password", 200, "site"},
		{"GET", "/assets", 200, "site"},
		{"GET", "/assets/a.js", 200, "js()"},
		{"GET", "/assets/velho.js", 404, ""},
		{"GET", "/../../etc/passwd", 400, ""},
		{"GET", "/api/nada", 404, ""},
		{"GET", "/api", 404, ""},
		{"GET", "/.well-known/nada", 404, ""},
		{"POST", "/login", 404, ""},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.content) {
			t.Errorf("%s %s: %d %q", c.method, c.path, w.Code, w.Body.String())
		}
		if c.status == 200 && w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s sem CSP", c.path)
		}
	}
}
