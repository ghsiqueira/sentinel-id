package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AddPasskeyInput struct {
	CeremonyID uuid.UUID       `json:"ceremony_id" binding:"required"`
	Name       string          `json:"name" binding:"required,max=100"`
	Credential json.RawMessage `json:"credential" binding:"required" swaggertype:"object"` // RegistrationResponseJSON
}

type PasskeyLoginInput struct {
	CeremonyID uuid.UUID       `json:"ceremony_id" binding:"required"`
	Credential json.RawMessage `json:"credential" binding:"required" swaggertype:"object"` // AuthenticationResponseJSON
}

// @Summary  Listar passkeys
// @Tags     passkeys
// @Security Bearer
// @Success  200 {array} models.Passkey
// @Router   /users/passkeys [get]
func (c *Controller) ListPasskeys(ctx *gin.Context) {
	passkeys, err := c.Service.Repo.Passkeys.ListByUser(ctx.Request.Context(), userID(ctx))
	respond(ctx, http.StatusOK, passkeys, err)
}

// @Summary  Iniciar o cadastro de uma passkey
// @Tags     passkeys
// @Security Bearer
// @Param    body body PasswordInput true "Senha atual"
// @Success  200 {object} services.PasskeyCeremony
// @Failure  403,429 {object} ErrorResponse
// @Router   /users/passkeys/init [post]
func (c *Controller) StartPasskey(ctx *gin.Context) {
	var in PasswordInput
	if !bind(ctx, &in) {
		return
	}
	ceremony, err := c.Service.StartPasskey(ctx.Request.Context(), userID(ctx), in.Password)
	respond(ctx, http.StatusOK, ceremony, err)
}

// @Summary  Concluir o cadastro de uma passkey
// @Tags     passkeys
// @Security Bearer
// @Param    body body AddPasskeyInput true "Resposta do navegador"
// @Success  204
// @Failure  400 {object} ErrorResponse
// @Router   /users/passkeys [post]
func (c *Controller) AddPasskey(ctx *gin.Context) {
	var in AddPasskeyInput
	if !bind(ctx, &in) {
		return
	}
	respond(ctx, http.StatusNoContent, nil,
		c.Service.AddPasskey(ctx.Request.Context(), userID(ctx), in.CeremonyID, in.Name, in.Credential, client(ctx)))
}

// @Summary  Remover uma passkey
// @Tags     passkeys
// @Security Bearer
// @Param    id path string true "ID da passkey"
// @Success  204
// @Failure  404 {object} ErrorResponse
// @Router   /users/passkeys/{id} [delete]
func (c *Controller) RemovePasskey(ctx *gin.Context) {
	respond(ctx, http.StatusNoContent, nil, c.Service.RemovePasskey(ctx.Request.Context(), userID(ctx), ctx.Param("id"), client(ctx)))
}

// @Summary  Iniciar login com passkey
// @Tags     passkeys
// @Success  200 {object} services.PasskeyCeremony
// @Failure  429 {object} ErrorResponse
// @Router   /auth/passkey/init [post]
func (c *Controller) StartPasskeyLogin(ctx *gin.Context) {
	ceremony, err := c.Service.StartPasskeyLogin(ctx.Request.Context(), client(ctx))
	respond(ctx, http.StatusOK, ceremony, err)
}

// @Summary  Entrar com passkey; dispensa senha e segundo fator
// @Tags     passkeys
// @Param    body body PasskeyLoginInput true "Resposta do navegador"
// @Success  200 {object} services.TokenPair
// @Failure  400,401 {object} ErrorResponse
// @Router   /auth/passkey/login [post]
func (c *Controller) PasskeyLogin(ctx *gin.Context) {
	var in PasskeyLoginInput
	if !bind(ctx, &in) {
		return
	}
	pair, err := c.Service.PasskeyLogin(ctx.Request.Context(), in.CeremonyID, in.Credential, client(ctx))
	respond(ctx, http.StatusOK, pair, err)
}
