package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"sentinel-id/internal/push"
	"sentinel-id/internal/security"
)

var (
	errNotifyClient = fail(http.StatusUnauthorized, "invalid_client", "Credenciais da aplicação inválidas")
	errNotifyText   = fail(http.StatusBadRequest, "invalid_notice", "Título de 1 a 80 letras e texto de até 300")
	errNoPush       = fail(http.StatusServiceUnavailable, "push_off", "Este Sentinel não está mandando avisos")
	errNoDevice     = fail(http.StatusConflict, "no_device", "O celular de confiança ainda não recebe avisos. Abra o Sentinel Guard.")
)

const noticeTTL = 24 * time.Hour

// Notify deixa um app conectado mandar um aviso ao celular de confiança do dono dele.
// Só ao dono: o Sentinel não guarda quem entrou em qual app, e assim nenhum app avisa quem não o criou.
func (s *Service) Notify(ctx context.Context, clientID, clientSecret, title, body string) error {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if title == "" || utf8.RuneCountInString(title) > 80 || utf8.RuneCountInString(body) > 300 {
		return errNotifyText
	}
	app, err := s.Repo.OAuth.AppByClientID(ctx, clientID)
	if err != nil {
		return orNotFound(err, errNotifyClient)
	}
	if !app.Confidential || subtle.ConstantTimeCompare(security.Hash(clientSecret), app.SecretHash) != 1 {
		return errNotifyClient
	}
	if err := s.limit(ctx, "notify:"+app.ID.String(), 60, time.Hour); err != nil {
		return err
	}
	if s.Push == nil {
		return errNoPush
	}
	token, err := s.Repo.Users.PushToken(ctx, app.OwnerID)
	if err != nil {
		return orNotFound(err, errNoDevice)
	}
	err = s.Push.Send(ctx, push.Message{Token: token, Title: title, Body: body, Channel: "notices"}, noticeTTL)
	if errors.Is(err, push.ErrUnregistered) {
		if err := s.Repo.Users.ForgetPushToken(ctx, app.OwnerID, token); err != nil {
			return err
		}
		return errNoDevice
	}
	return err
}
