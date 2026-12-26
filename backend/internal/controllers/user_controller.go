package controllers

import (
	"errors"
	"net/http"
	"sentinel-id/internal/repositories"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SessionResponse struct {
	ID         uuid.UUID `json:"id"`
	DeviceInfo string    `json:"device_info"`
	IPAddress  string    `json:"ip_address"`
	Location   string    `json:"location"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	IsCurrent  bool      `json:"is_current"`
}

type PasswordInput struct {
	Password string `json:"password" binding:"required,max=128"`
}

type CodeInput struct {
	Code string `json:"code" binding:"required,max=32"`
}

type DisableMFAInput struct {
	PasswordInput
	CodeInput
}

type TrustedDeviceInput struct {
	Name      string `json:"name" binding:"required,max=100"`
	PublicKey string `json:"public_key" binding:"required"` // Ed25519 em base64
	Password  string `json:"password" binding:"required,max=128"`
}

type PushTokenInput struct {
	Token     string `json:"token" binding:"required,max=4096"`
	Signature string `json:"signature" binding:"required"` // Ed25519 em base64
}

type ApproveInput struct {
	Signature string `json:"signature" binding:"required"` // Ed25519 em base64
}

// @Summary  Perfil do usuário logado
// @Tags     users
// @Security Bearer
// @Success  200 {object} services.Profile
// @Router   /users/me [get]
func (c *Controller) Me(ctx *gin.Context) {
	profile, err := c.Service.Profile(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, profile, err)
}

// @Summary  Listar sessões ativas
// @Tags     users
// @Security Bearer
// @Success  200 {array} SessionResponse
// @Router   /users/sessions [get]
func (c *Controller) ListSessions(ctx *gin.Context) {
	sessions, err := c.Service.Repo.Sessions.ListByUser(ctx.Request.Context(), userID(ctx))
	current := ctx.MustGet("sessionID").(uuid.UUID)
	response := make([]SessionResponse, 0, len(sessions))
	for _, s := range sessions {
		response = append(response, SessionResponse{s.ID, s.DeviceInfo, s.IPAddress, s.Location, s.CreatedAt, s.LastUsedAt, s.ID == current})
	}
	respond(ctx, http.StatusOK, response, err)
}

// @Summary  Revogar uma sessão
// @Tags     users
// @Security Bearer
// @Param    id path string true "ID da sessão"
// @Success  204
// @Failure  404 {object} ErrorResponse
// @Router   /users/sessions/{id} [delete]
func (c *Controller) RevokeSession(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.RevokeSession(ctx.Request.Context(), ctx.Param("id"), userID(ctx), client(ctx)))
}

// @Summary  Kill switch: revogar todas as sessões
// @Tags     users
// @Security Bearer
// @Success  204
// @Router   /users/revoke-all [post]
func (c *Controller) RevokeAll(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.RevokeAll(ctx.Request.Context(), userID(ctx), client(ctx)))
}

// @Summary  Em quais apps você entrou com o Sentinel, quando e de onde
// @Tags     users
// @Security Bearer
// @Success  200 {array} models.AppUse
// @Router   /users/apps [get]
func (c *Controller) MyApps(ctx *gin.Context) {
	uses, err := c.Service.MyApps(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, uses, err)
}

// @Summary  Desconectar de um app: ele encerra as suas sessões
// @Tags     users
// @Security Bearer
// @Param    id path string true "ID da aplicação"
// @Success  204
// @Failure  404,502 {object} ErrorResponse
// @Router   /users/apps/{id} [delete]
func (c *Controller) DisconnectApp(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.DisconnectApp(ctx.Request.Context(), ctx.Param("id"), userID(ctx), client(ctx)))
}

// @Summary  Baixar tudo que o Sentinel guarda sobre você (sem senhas nem segredos)
// @Tags     users
// @Security Bearer
// @Success  200 {object} services.MyData
// @Router   /users/export [get]
func (c *Controller) Export(ctx *gin.Context) {
	data, err := c.Service.Export(ctx.Request.Context(), userID(ctx))
	if err == nil {
		ctx.Header("Content-Disposition", `attachment; filename="sentinel-meus-dados.json"`)
		ctx.Header("Cache-Control", "no-store")
	}
	respond(ctx, http.StatusOK, data, err)
}

// @Summary  Histórico de segurança (últimos 50 eventos)
// @Tags     users
// @Security Bearer
// @Success  200 {array} models.AuditLog
// @Router   /users/audit-logs [get]
func (c *Controller) AuditLogs(ctx *gin.Context) {
	logs, err := c.Service.Repo.Audit.ListByUser(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, logs, err)
}

// @Summary  Gerar segredo TOTP (ainda não ativa o MFA)
// @Tags     mfa
// @Security Bearer
// @Param    body body PasswordInput true "Senha atual"
// @Success  200 {object} services.MFASetup
// @Router   /users/mfa/setup [post]
func (c *Controller) SetupMFA(ctx *gin.Context) {
	var in PasswordInput
	if !bind(ctx, &in) {
		return
	}
	setup, err := c.Service.SetupMFA(ctx.Request.Context(), userID(ctx), in.Password)
	respond(ctx, http.StatusOK, setup, err)
}

// @Summary  Ativar MFA confirmando o primeiro código
// @Tags     mfa
// @Security Bearer
// @Param    body body CodeInput true "Código TOTP"
// @Success  200 {object} map[string][]string
// @Router   /users/mfa/enable [post]
func (c *Controller) EnableMFA(ctx *gin.Context) {
	var in CodeInput
	if !bind(ctx, &in) {
		return
	}
	codes, err := c.Service.EnableMFA(ctx.Request.Context(), userID(ctx), in.Code, client(ctx))
	respond(ctx, http.StatusOK, gin.H{"recovery_codes": codes}, err)
}

// @Summary  Desativar MFA
// @Tags     mfa
// @Security Bearer
// @Param    body body DisableMFAInput true "Senha e código"
// @Success  204
// @Router   /users/mfa/disable [post]
func (c *Controller) DisableMFA(ctx *gin.Context) {
	var in DisableMFAInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil, c.Service.DisableMFA(ctx.Request.Context(), userID(ctx), in.Password, in.Code, client(ctx)))
}

// @Summary  Registrar a chave pública do celular de confiança
// @Tags     passwordless
// @Security Bearer
// @Param    body body TrustedDeviceInput true "Dispositivo"
// @Success  204
// @Router   /users/trusted-device [put]
func (c *Controller) TrustDevice(ctx *gin.Context) {
	var in TrustedDeviceInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil,
		c.Service.TrustDevice(ctx.Request.Context(), userID(ctx), in.Name, in.PublicKey, in.Password, client(ctx)))
}

// @Summary  Remover o celular de confiança
// @Tags     passwordless
// @Security Bearer
// @Success  204
// @Router   /users/trusted-device [delete]
func (c *Controller) RemoveTrustedDevice(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.RemoveTrustedDevice(ctx.Request.Context(), userID(ctx), client(ctx)))
}

// @Summary  Registrar onde o celular de confiança recebe avisos
// @Tags     passwordless
// @Security Bearer
// @Param    body body PushTokenInput true "Token do Firebase assinado pelo celular"
// @Success  204
// @Failure  403 {object} ErrorResponse
// @Router   /users/trusted-device/push-token [put]
func (c *Controller) SetPushToken(ctx *gin.Context) {
	var in PushTokenInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil, c.Service.SetPushToken(ctx.Request.Context(), userID(ctx), in.Token, in.Signature))
}

// @Summary  Aviso de login pendente para o celular (204 se não houver)
// @Tags     passwordless
// @Security Bearer
// @Success  200 {object} models.LoginRequest
// @Success  204
// @Router   /users/login-requests/pending [get]
func (c *Controller) PendingPrompt(ctx *gin.Context) {
	request, err := c.Service.PendingPrompt(ctx.Request.Context(), userID(ctx))
	if err == nil && request == nil {
		ctx.Status(http.StatusNoContent)
		return
	}
	respond(ctx, http.StatusOK, request, err)
}

// @Summary  Detalhes de um pedido de login (usado após ler o QR)
// @Tags     passwordless
// @Security Bearer
// @Param    id path string true "ID do pedido"
// @Success  200 {object} models.LoginRequest
// @Router   /users/login-requests/{id} [get]
func (c *Controller) GetLoginRequest(ctx *gin.Context) {
	request, err := c.Service.LoginRequest(ctx.Request.Context(), ctx.Param("id"), userID(ctx))
	respond(ctx, http.StatusOK, request, err)
}

// @Summary  Aprovar login com a assinatura do celular de confiança
// @Tags     passwordless
// @Security Bearer
// @Param    id path string true "ID do pedido"
// @Param    body body ApproveInput true "Assinatura"
// @Success  204
// @Failure  403,404 {object} ErrorResponse
// @Router   /users/login-requests/{id}/approve [post]
func (c *Controller) ApproveLogin(ctx *gin.Context) {
	var in ApproveInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil,
		c.Service.Approve(ctx.Request.Context(), ctx.Param("id"), userID(ctx), in.Signature, client(ctx)))
}

// @Summary  Negar um pedido de login
// @Tags     passwordless
// @Security Bearer
// @Param    id path string true "ID do pedido"
// @Success  204
// @Router   /users/login-requests/{id}/reject [post]
func (c *Controller) RejectLogin(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.Reject(ctx.Request.Context(), ctx.Param("id"), userID(ctx), client(ctx)))
}

// @Summary  A versão mais nova do Sentinel Guard (204 se ainda não tem)
// @Tags     guard
// @Security Bearer
// @Success  200 {object} models.GuardRelease
// @Router   /guard/latest [get]
func (c *Controller) GuardLatest(ctx *gin.Context) {
	release, err := c.Service.Repo.Guard.Latest(ctx.Request.Context())
	if errors.Is(err, repositories.ErrNotFound) {
		ctx.Status(http.StatusNoContent)
		return
	}
	respond(ctx, http.StatusOK, release, err)
}

// @Summary  Baixar o APK de uma versão do Sentinel Guard
// @Tags     guard
// @Security Bearer
// @Param    code path int true "O número da versão"
// @Router   /guard/{code}/apk [get]
func (c *Controller) GuardAPK(ctx *gin.Context) {
	code, err := strconv.Atoi(ctx.Param("code"))
	if err != nil {
		ctx.Status(http.StatusNotFound)
		return
	}
	apk, err := c.Service.Repo.Guard.APK(ctx.Request.Context(), code)
	if errors.Is(err, repositories.ErrNotFound) {
		ctx.JSON(http.StatusNotFound, ErrorResponse{"not_found", "Essa versão não está mais disponível"})
		return
	}
	if err != nil {
		respond(ctx, 0, nil, err)
		return
	}
	ctx.Data(http.StatusOK, "application/vnd.android.package-archive", apk)
}
