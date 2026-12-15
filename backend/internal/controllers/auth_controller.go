package controllers

import (
	"net/http"
	"sentinel-id/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,max=128"`
}

type MFAVerifyInput struct {
	MFAToken string `json:"mfa_token" binding:"required"`
	Code     string `json:"code" binding:"required,max=32"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordInput struct {
	Email string `json:"email" binding:"required,email,max=255"`
}

type ResetPasswordInput struct {
	Token    string `json:"token" binding:"required,max=128"`
	Password string `json:"password" binding:"required,max=128"`
}

type PromptInput struct {
	Email string `json:"email" binding:"required,email"`
}

type PollInput struct {
	RequestID uuid.UUID `json:"request_id" binding:"required"`
	PollToken string    `json:"poll_token" binding:"required"`
}

type PollResponse struct {
	Status string `json:"status"`
	*services.TokenPair
}

// @Summary  Registrar novo usuário
// @Tags     auth
// @Param    body body services.RegisterInput true "Dados"
// @Success  201
// @Failure  400,409,429 {object} ErrorResponse
// @Router   /auth/register [post]
func (c *Controller) Register(ctx *gin.Context) {
	var in services.RegisterInput
	if !bind(ctx, &in) {
		return
	}
	user, err := c.Service.Register(ctx.Request.Context(), in, client(ctx))
	if err != nil {
		respond(ctx, 0, nil, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"user_id": user.ID})
}

// @Summary  Login com senha (pode exigir segundo fator)
// @Tags     auth
// @Param    body body LoginInput true "Credenciais"
// @Success  200 {object} services.LoginResult
// @Failure  401,429 {object} ErrorResponse
// @Router   /auth/login [post]
func (c *Controller) Login(ctx *gin.Context) {
	var in LoginInput
	if !bind(ctx, &in) {
		return
	}
	result, err := c.Service.Login(ctx.Request.Context(), in.Email, in.Password, client(ctx))
	respond(ctx, http.StatusOK, result, err)
}

// @Summary  Concluir login com TOTP ou código de recuperação
// @Tags     auth
// @Param    body body MFAVerifyInput true "Código"
// @Success  200 {object} services.TokenPair
// @Failure  401,403,429 {object} ErrorResponse
// @Router   /auth/mfa/verify [post]
func (c *Controller) VerifyMFA(ctx *gin.Context) {
	var in MFAVerifyInput
	if !bind(ctx, &in) {
		return
	}
	pair, err := c.Service.VerifyMFA(ctx.Request.Context(), in.MFAToken, in.Code, client(ctx))
	respond(ctx, http.StatusOK, pair, err)
}

// @Summary  Trocar o refresh token por um novo par (uso único)
// @Tags     auth
// @Param    body body RefreshInput true "Refresh token"
// @Success  200 {object} services.TokenPair
// @Failure  401 {object} ErrorResponse
// @Router   /auth/refresh [post]
func (c *Controller) Refresh(ctx *gin.Context) {
	var in RefreshInput
	if !bind(ctx, &in) {
		return
	}
	pair, err := c.Service.Refresh(ctx.Request.Context(), in.RefreshToken, client(ctx))
	respond(ctx, http.StatusOK, pair, err)
}

// @Summary  Encerrar a sessão do refresh token
// @Tags     auth
// @Param    body body RefreshInput true "Refresh token"
// @Success  204
// @Router   /auth/logout [post]
func (c *Controller) Logout(ctx *gin.Context) {
	var in RefreshInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil, c.Service.Logout(ctx.Request.Context(), in.RefreshToken, client(ctx)))
}

// @Summary  Pedir o link de recuperação de senha
// @Description A resposta é a mesma quando o e-mail não tem conta.
// @Tags     auth
// @Param    body body ForgotPasswordInput true "E-mail"
// @Success  202
// @Failure  429 {object} ErrorResponse
// @Router   /auth/password/forgot [post]
func (c *Controller) ForgotPassword(ctx *gin.Context) {
	var in ForgotPasswordInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusAccepted, nil, c.Service.ForgotPassword(ctx.Request.Context(), in.Email, client(ctx)))
}

// @Summary  Criar nova senha com o link recebido; encerra todas as sessões
// @Tags     auth
// @Param    body body ResetPasswordInput true "Token e nova senha"
// @Success  204
// @Failure  400,429 {object} ErrorResponse
// @Router   /auth/password/reset [post]
func (c *Controller) ResetPassword(ctx *gin.Context) {
	var in ResetPasswordInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil, c.Service.ResetPassword(ctx.Request.Context(), in.Token, in.Password, client(ctx)))
}

// @Summary  Iniciar login por QR Code
// @Tags     passwordless
// @Success  200 {object} services.StartedLogin
// @Router   /auth/qr/init [post]
func (c *Controller) StartQR(ctx *gin.Context) {
	started, err := c.Service.StartQR(ctx.Request.Context(), client(ctx))
	respond(ctx, http.StatusOK, started, err)
}

// @Summary  Iniciar login por aprovação no celular
// @Tags     passwordless
// @Param    body body PromptInput true "E-mail"
// @Success  200 {object} services.StartedLogin
// @Router   /auth/prompt/init [post]
func (c *Controller) StartPrompt(ctx *gin.Context) {
	var in PromptInput
	if !bind(ctx, &in) {
		return
	}
	started, err := c.Service.StartPrompt(ctx.Request.Context(), in.Email, client(ctx))
	respond(ctx, http.StatusOK, started, err)
}

// @Summary  Consultar um login sem senha
// @Tags     passwordless
// @Param    body body PollInput true "Pedido"
// @Success  200 {object} PollResponse
// @Failure  404 {object} ErrorResponse
// @Router   /auth/passwordless/poll [post]
func (c *Controller) Poll(ctx *gin.Context) {
	var in PollInput
	if !bind(ctx, &in) {
		return
	}
	status, pair, err := c.Service.Poll(ctx.Request.Context(), in.RequestID, in.PollToken, client(ctx))
	respond(ctx, http.StatusOK, PollResponse{status, pair}, err)
}
