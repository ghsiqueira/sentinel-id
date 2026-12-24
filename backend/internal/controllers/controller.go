package controllers

import (
	"errors"
	"log"
	"net/http"
	"sentinel-id/internal/alerts"
	"sentinel-id/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Controller struct {
	Service *services.Service
	Issuer  string
}

type ErrorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

func client(ctx *gin.Context) services.Client {
	return services.Client{IP: ctx.ClientIP(), UserAgent: ctx.GetHeader("User-Agent")}
}

func userID(ctx *gin.Context) uuid.UUID { return ctx.MustGet("userID").(uuid.UUID) }

// bind lê o JSON e já responde 400 quando ele é inválido.
func bind(ctx *gin.Context, input any) bool {
	if err := ctx.ShouldBindJSON(input); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{"invalid_request", "Dados ausentes ou inválidos"})
		return false
	}
	return true
}

// respond envia o resultado; erros inesperados vão para o log, nunca para o cliente.
func respond(ctx *gin.Context, status int, body any, err error) {
	if err == nil {
		if body == nil {
			ctx.Status(status)
			return
		}
		ctx.JSON(status, body)
		return
	}
	var expected *services.Error
	if errors.As(err, &expected) {
		ctx.JSON(expected.Status, ErrorResponse{expected.Code, expected.Message})
		return
	}
	log.Printf("%s %s: %v", ctx.Request.Method, ctx.FullPath(), err)
	alerts.Report(err.Error(), ctx.Request.Method+" "+ctx.FullPath())
	ctx.JSON(http.StatusInternalServerError, ErrorResponse{"internal", "Erro interno"})
}
