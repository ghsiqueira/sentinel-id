package server

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; object-src 'none'"

// web entrega o site compilado; caminhos desconhecidos recebem o index.html, pois as rotas são do React.
func web(dir string) gin.HandlerFunc {
	files := os.DirFS(dir)
	return func(ctx *gin.Context) {
		name := strings.TrimPrefix(path.Clean("/"+ctx.Request.URL.Path), "/")
		isAsset := strings.HasPrefix(name, "assets/")
		for _, prefix := range []string{"api/", ".well-known/"} {
			if strings.HasPrefix(name+"/", prefix) {
				return // 404 de verdade
			}
		}
		if ctx.Request.Method != http.MethodGet && ctx.Request.Method != http.MethodHead {
			return
		}
		if info, err := fs.Stat(files, name); err != nil || info.IsDir() {
			if isAsset {
				return
			}
			name = "index.html"
		}

		h := ctx.Writer.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if isAsset {
			h.Set("Cache-Control", "public, max-age=31536000, immutable") // o nome muda a cada versão
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		http.ServeFileFS(ctx.Writer, ctx.Request, files, name)
	}
}
