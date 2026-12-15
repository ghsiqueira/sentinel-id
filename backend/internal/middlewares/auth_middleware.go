package middlewares

import (
	"net/http"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"strings"

	"github.com/gin-gonic/gin"
)

// Auth valida o JWT e confere no banco se a sessão ainda existe, o que torna a revogação imediata.
func Auth(tokens *security.Tokens, sessions *repositories.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		unauthorized := func() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "session_expired", "error": "Sessão expirada ou revogada"})
		}
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok {
			unauthorized()
			return
		}
		userID, sessionID, err := tokens.ParseAccess(raw)
		if err != nil {
			unauthorized()
			return
		}
		active, err := sessions.Active(c.Request.Context(), sessionID, userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": "internal", "error": "Erro interno"})
			return
		}
		if !active {
			unauthorized()
			return
		}
		c.Set("userID", userID)
		c.Set("sessionID", sessionID)
		c.Next()
	}
}
