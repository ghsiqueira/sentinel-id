// Package server monta as dependências e as rotas da API.
package server

import (
	"fmt"
	"net/http"
	"sentinel-id/internal/alerts"
	"sentinel-id/internal/config"
	"sentinel-id/internal/controllers"
	"sentinel-id/internal/mail"
	"sentinel-id/internal/middlewares"
	"sentinel-id/internal/push"
	"sentinel-id/internal/ratelimit"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"sentinel-id/internal/services"

	_ "sentinel-id/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func New(cfg config.Config, db *pgxpool.Pool, rdb *redis.Client) (*gin.Engine, error) {
	key, err := security.SigningKey(cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	tokens, err := security.NewTokens(cfg.JWTSecret, cfg.IssuerURL, key)
	if err != nil {
		return nil, err
	}
	box, err := security.NewBox(cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	sender, err := push.New(cfg.FirebaseAccount, cfg.FCMURL)
	if err != nil {
		return nil, err
	}
	passkeys, err := services.NewWebAuthn(cfg.IssuerURL)
	if err != nil {
		return nil, err
	}
	repo := repositories.New(db)
	c := &controllers.Controller{Issuer: cfg.IssuerURL, Service: &services.Service{
		Repo: repo, Tokens: tokens, Box: box, Limiter: &ratelimit.Limiter{RDB: rdb}, GeoIP: cfg.GeoIPEnabled,
		Mailer: &mail.Mailer{URL: cfg.BrevoURL, APIKey: cfg.BrevoAPIKey, From: cfg.MailFrom}, WebURL: cfg.IssuerURL,
		Push: sender, WebAuthn: passkeys,
	}}

	r := gin.New()
	r.Use(gin.Logger(), gin.CustomRecovery(func(ctx *gin.Context, problem any) {
		alerts.Report(fmt.Sprintf("panic: %v", problem), ctx.Request.Method+" "+ctx.FullPath())
		ctx.AbortWithStatus(http.StatusInternalServerError)
	}))
	// X-Forwarded-For é sempre ignorado: o cliente consegue forjá-lo.
	r.TrustedPlatform = cfg.ClientIPHeader
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	r.Use(func(ctx *gin.Context) {
		ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, 64<<10)
	})
	// Liberar qualquer origem é seguro aqui: a API usa Bearer token, nunca cookies.
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:    []string{"Content-Type", "Authorization"},
	}))

	r.GET("/healthz", func(ctx *gin.Context) {
		if db.Ping(ctx.Request.Context()) != nil || rdb.Ping(ctx.Request.Context()).Err() != nil {
			ctx.Status(http.StatusServiceUnavailable)
			return
		}
		ctx.Status(http.StatusOK)
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/.well-known/openid-configuration", c.Discovery)
	r.GET("/.well-known/jwks.json", c.JWKS)

	requireAuth := middlewares.Auth(tokens, repo.Sessions)
	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/register", c.Register)
	auth.POST("/login", c.Login)
	auth.POST("/mfa/verify", c.VerifyMFA)
	auth.POST("/refresh", c.Refresh)
	auth.POST("/logout", c.Logout)
	auth.POST("/password/forgot", c.ForgotPassword)
	auth.POST("/password/reset", c.ResetPassword)
	auth.POST("/qr/init", c.StartQR)
	auth.POST("/prompt/init", c.StartPrompt)
	auth.POST("/passwordless/poll", c.Poll)
	auth.POST("/passkey/init", c.StartPasskeyLogin)
	auth.POST("/passkey/login", c.PasskeyLogin)

	users := api.Group("/users", requireAuth)
	users.GET("/me", c.Me)
	users.GET("/sessions", c.ListSessions)
	users.DELETE("/sessions/:id", c.RevokeSession)
	users.POST("/revoke-all", c.RevokeAll)
	users.GET("/audit-logs", c.AuditLogs)
	users.GET("/apps", c.MyApps)
	users.DELETE("/apps/:id", c.DisconnectApp)
	users.GET("/export", c.Export)
	users.POST("/mfa/setup", c.SetupMFA)
	users.POST("/mfa/enable", c.EnableMFA)
	users.POST("/mfa/disable", c.DisableMFA)
	users.GET("/passkeys", c.ListPasskeys)
	users.POST("/passkeys/init", c.StartPasskey)
	users.POST("/passkeys", c.AddPasskey)
	users.DELETE("/passkeys/:id", c.RemovePasskey)
	users.PUT("/trusted-device", c.TrustDevice)
	users.DELETE("/trusted-device", c.RemoveTrustedDevice)
	users.PUT("/trusted-device/push-token", c.SetPushToken)
	users.GET("/login-requests/pending", c.PendingPrompt)
	users.GET("/login-requests/:id", c.GetLoginRequest)
	users.POST("/login-requests/:id/approve", c.ApproveLogin)
	users.POST("/login-requests/:id/reject", c.RejectLogin)

	apps := api.Group("/applications", requireAuth)
	apps.GET("", c.ListApps)
	apps.POST("", c.CreateApp)
	apps.DELETE("/:id", c.DeleteApp)
	apps.POST("/:id/rotate-secret", c.RotateAppSecret)
	apps.GET("/access", c.AppAccess)

	// Conectar com um clique: o projeto pede e busca a chave; o dono vê e decide logado.
	api.POST("/connect", c.StartConnect)
	api.POST("/connect/poll", c.PollConnect)
	api.POST("/notify", c.Notify)
	api.GET("/connect/:code", requireAuth, c.ConnectInfo)
	api.POST("/connect/:code", requireAuth, c.DecideConnect)

	api.GET("/guard/latest", requireAuth, c.GuardLatest)
	api.GET("/guard/:code/apk", requireAuth, c.GuardAPK)

	api.GET("/oauth/authorize", c.AuthorizeInfo)
	api.POST("/oauth/authorize", requireAuth, c.Authorize)
	api.POST("/oauth/token", c.Token)
	api.GET("/oauth/userinfo", c.UserInfo)

	if cfg.WebDir != "" {
		r.NoRoute(web(cfg.WebDir))
	}
	return r, nil
}
