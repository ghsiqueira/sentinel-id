package controllers

import (
	"errors"
	"net/http"
	"net/url"
	"sentinel-id/internal/services"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthorizeDecision struct {
	services.AuthorizeInput
	Approved bool `json:"approved"`
}

// @Summary  Listar minhas aplicações
// @Tags     applications
// @Security Bearer
// @Success  200 {array} models.Application
// @Router   /applications [get]
func (c *Controller) ListApps(ctx *gin.Context) {
	apps, err := c.Service.Repo.OAuth.ListApps(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, apps, err)
}

// @Summary  Criar aplicação (o client_secret só aparece aqui)
// @Tags     applications
// @Security Bearer
// @Param    body body services.AppInput true "Aplicação"
// @Success  201 {object} services.AppWithSecret
// @Router   /applications [post]
func (c *Controller) CreateApp(ctx *gin.Context) {
	var in services.AppInput
	if !bind(ctx, &in) {
		return
	}
	app, err := c.Service.CreateApp(ctx.Request.Context(), userID(ctx), in, client(ctx))
	respond(ctx, http.StatusCreated, app, err)
}

// @Summary  Excluir aplicação
// @Tags     applications
// @Security Bearer
// @Param    id path string true "ID"
// @Success  204
// @Router   /applications/{id} [delete]
func (c *Controller) DeleteApp(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.DeleteApp(ctx.Request.Context(), ctx.Param("id"), userID(ctx), client(ctx)))
}

// @Summary  Gerar novo client_secret
// @Tags     applications
// @Security Bearer
// @Param    id path string true "ID"
// @Success  200 {object} map[string]string
// @Router   /applications/{id}/rotate-secret [post]
func (c *Controller) RotateAppSecret(ctx *gin.Context) {
	secret, err := c.Service.RotateAppSecret(ctx.Request.Context(), ctx.Param("id"), userID(ctx), client(ctx))
	respond(ctx, http.StatusOK, gin.H{"client_secret": secret}, err)
}

// @Summary  Validar um pedido de autorização e obter dados da tela de consentimento
// @Tags     oauth
// @Param    client_id query string true "Client ID"
// @Param    redirect_uri query string true "URI de retorno"
// @Success  200 {object} services.Consent
// @Router   /oauth/authorize [get]
func (c *Controller) AuthorizeInfo(ctx *gin.Context) {
	var in services.AuthorizeInput
	_ = ctx.ShouldBindQuery(&in) // só strings: não há o que falhar; o service valida
	consent, err := c.Service.AuthorizeInfo(ctx.Request.Context(), in)
	respond(ctx, http.StatusOK, consent, err)
}

// @Summary  Registrar a decisão do usuário e obter a URL de retorno
// @Tags     oauth
// @Security Bearer
// @Param    body body AuthorizeDecision true "Decisão"
// @Success  200 {object} map[string]string
// @Router   /oauth/authorize [post]
func (c *Controller) Authorize(ctx *gin.Context) {
	var in AuthorizeDecision
	if !bind(ctx, &in) {
		return
	}
	target, err := c.Service.Authorize(ctx.Request.Context(), in.AuthorizeInput, in.Approved,
		userID(ctx), ctx.MustGet("sessionID").(uuid.UUID), client(ctx))
	respond(ctx, http.StatusOK, gin.H{"redirect_to": target}, err)
}

// oauthError segue o formato da RFC 6749, que bibliotecas OAuth esperam.
func oauthError(ctx *gin.Context, err error) {
	var expected *services.Error
	if !errors.As(err, &expected) {
		respond(ctx, 0, nil, err)
		return
	}
	if expected.Code == "invalid_client" {
		ctx.Header("WWW-Authenticate", `Basic realm="sentinel-id"`)
	}
	ctx.JSON(expected.Status, gin.H{"error": expected.Code, "error_description": expected.Message})
}

// @Summary  Trocar código de autorização por tokens
// @Tags     oauth
// @Accept   x-www-form-urlencoded
// @Param    grant_type formData string true "authorization_code"
// @Param    code formData string true "Código"
// @Param    redirect_uri formData string true "URI de retorno"
// @Param    client_id formData string false "Client ID (ou HTTP Basic)"
// @Param    client_secret formData string false "Client secret (ou HTTP Basic)"
// @Param    code_verifier formData string true "PKCE"
// @Success  200 {object} services.OAuthTokens
// @Router   /oauth/token [post]
func (c *Controller) Token(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	if ctx.PostForm("grant_type") != "authorization_code" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "unsupported_grant_type"})
		return
	}
	id, secret := ctx.PostForm("client_id"), ctx.PostForm("client_secret")
	if user, pass, ok := ctx.Request.BasicAuth(); ok {
		// No HTTP Basic do OAuth os dois campos chegam codificados como formulário.
		id, _ = url.QueryUnescape(user)
		secret, _ = url.QueryUnescape(pass)
	}
	tokens, err := c.Service.ExchangeCode(ctx.Request.Context(), id, secret, ctx.PostForm("code"),
		ctx.PostForm("redirect_uri"), ctx.PostForm("code_verifier"), client(ctx))
	if err != nil {
		oauthError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, tokens)
}

// @Summary  Dados do usuário, conforme os escopos consentidos
// @Tags     oauth
// @Security Bearer
// @Success  200 {object} map[string]string
// @Router   /oauth/userinfo [get]
func (c *Controller) UserInfo(ctx *gin.Context) {
	info, err := c.Service.UserInfo(ctx.Request.Context(), strings.TrimPrefix(ctx.GetHeader("Authorization"), "Bearer "))
	if err != nil {
		oauthError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, info)
}

func (c *Controller) Discovery(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"issuer":                                c.Issuer,
		"authorization_endpoint":                c.Issuer + "/oauth/authorize",
		"token_endpoint":                        c.Issuer + "/api/oauth/token",
		"userinfo_endpoint":                     c.Issuer + "/api/oauth/userinfo",
		"jwks_uri":                              c.Issuer + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"ES256"},
		"scopes_supported":                      []string{"openid", "profile", "email"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post", "none"},
		"code_challenge_methods_supported":      []string{"S256"},
		"claims_supported":                      []string{"sub", "name", "email"},
		"backchannel_logout_supported":          true,
	})
}

func (c *Controller) JWKS(ctx *gin.Context) { ctx.JSON(http.StatusOK, c.Service.Tokens.JWKS()) }

// @Summary  Saber se a conta pode cadastrar aplicações (só o dono do Sentinel)
// @Tags     applications
// @Security Bearer
// @Success  200 {object} map[string]bool
// @Router   /applications/access [get]
func (c *Controller) AppAccess(ctx *gin.Context) {
	ok, err := c.Service.CanManageApps(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, gin.H{"can_manage": ok}, err)
}

// @Summary  Pedir para conectar um projeto (o dono aprova em approve_url)
// @Tags     connect
// @Param    body body services.AppInput true "O projeto"
// @Success  201 {object} services.ConnectStart
// @Router   /connect [post]
func (c *Controller) StartConnect(ctx *gin.Context) {
	var in services.AppInput
	if !bind(ctx, &in) {
		return
	}
	out, err := c.Service.StartConnect(ctx.Request.Context(), in, client(ctx))
	respond(ctx, http.StatusCreated, out, err)
}

type ConnectPoll struct {
	Request string `json:"request" binding:"required,max=100"`
}

// @Summary  Buscar a chave depois da aprovação (entregue uma vez só)
// @Tags     connect
// @Param    body body ConnectPoll true "Token do pedido"
// @Success  200 {object} services.ConnectResult
// @Router   /connect/poll [post]
func (c *Controller) PollConnect(ctx *gin.Context) {
	var in ConnectPoll
	if !bind(ctx, &in) {
		return
	}
	out, err := c.Service.PollConnect(ctx.Request.Context(), in.Request)
	respond(ctx, http.StatusOK, out, err)
}

// @Summary  Ver o pedido de conexão
// @Tags     connect
// @Security Bearer
// @Param    code path string true "Código"
// @Success  200 {object} services.ConnectInfo
// @Router   /connect/{code} [get]
func (c *Controller) ConnectInfo(ctx *gin.Context) {
	out, err := c.Service.ConnectInfo(ctx.Request.Context(), ctx.Param("code"), userID(ctx))
	respond(ctx, http.StatusOK, out, err)
}

type ConnectDecision struct {
	Approved bool `json:"approved"`
}

// @Summary  Aprovar ou recusar o pedido de conexão
// @Tags     connect
// @Security Bearer
// @Param    code path string true "Código"
// @Param    body body ConnectDecision true "Decisão"
// @Success  204
// @Router   /connect/{code} [post]
func (c *Controller) DecideConnect(ctx *gin.Context) {
	var in ConnectDecision
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil,
		c.Service.DecideConnect(ctx.Request.Context(), ctx.Param("code"), in.Approved, userID(ctx), client(ctx)))
}

type Notice struct {
	Title string `json:"title" binding:"required,max=400"`
	Body  string `json:"body" binding:"max=1500"`
}

// @Summary  Mandar um aviso ao celular do dono do app
// @Description A aplicação se identifica com client_id e client_secret (HTTP Basic). Chega no Sentinel Guard.
// @Tags     connect
// @Param    body body Notice true "Aviso"
// @Success  204
// @Router   /notify [post]
func (c *Controller) Notify(ctx *gin.Context) {
	var in Notice
	if !bind(ctx, &in) {
		return
	}
	id, secret, _ := ctx.Request.BasicAuth()
	respond(ctx, http.StatusNoContent, nil, c.Service.Notify(ctx.Request.Context(), id, secret, in.Title, in.Body))
}
