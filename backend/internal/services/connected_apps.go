package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"sentinel-id/internal/models"

	"github.com/google/uuid"
)

// Desconectar um app segue o OpenID Connect Back-Channel Logout: o Sentinel manda ao app um token assinado,
// e o app encerra as sessões daquela pessoa. O endereço fica ao lado do de retorno do login:
// https://app/api/auth/callback -> https://app/api/auth/backchannel-logout

var (
	errAppUse      = fail(http.StatusNotFound, "not_found", "Você não está conectado a este app")
	errAppNoLogout = fail(http.StatusBadGateway, "logout_unsupported", "Este app ainda não aceita ser desconectado pelo Sentinel. Saia por dentro dele")
	errAppOffline  = fail(http.StatusBadGateway, "app_unavailable", "O app não respondeu, então você continua conectado nele. Tente de novo em um minuto")
)

// O app pode estar numa hospedagem gratuita, que leva até um minuto para acordar.
var logoutClient = &http.Client{
	Timeout:       80 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// appHome escolhe, entre os retornos cadastrados, o endereço público do app (o localhost é só do desenvolvimento).
func appHome(redirects []string) *url.URL {
	var first *url.URL
	for _, raw := range redirects {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		if u.Scheme == "https" {
			return u
		}
		if first == nil {
			first = u
		}
	}
	return first
}

// MyApps diz em quais apps a pessoa entrou com o Sentinel, quando, de onde e se continua conectada.
func (s *Service) MyApps(ctx context.Context, userID uuid.UUID) ([]models.AppUse, error) {
	uses, err := s.Repo.Audit.AppUses(ctx, userID)
	if uses == nil {
		uses = []models.AppUse{}
	}
	for i := range uses {
		if u := appHome(uses[i].RedirectURIs); u != nil {
			uses[i].URL = u.Scheme + "://" + u.Host
		}
	}
	return uses, err
}

func (s *Service) sendLogout(ctx context.Context, use models.AppUse, userID uuid.UUID) error {
	target := appHome(use.RedirectURIs)
	if target == nil {
		return errAppNoLogout
	}
	token, err := s.Tokens.Logout(userID, use.ClientID)
	if err != nil {
		return err
	}
	end := url.URL{Scheme: target.Scheme, Host: target.Host, Path: path.Join("/", path.Dir(target.Path), "backchannel-logout")}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, end.String(), strings.NewReader(url.Values{"logout_token": {token}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := logoutClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w (%v)", errAppOffline, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent:
		return nil
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		return errAppNoLogout
	}
	return fmt.Errorf("%w (status %d)", errAppOffline, resp.StatusCode)
}

// disconnect só anota a saída depois que o app confirma: a lista nunca diz "desconectado" sem ser verdade.
func (s *Service) disconnect(ctx context.Context, use models.AppUse, userID uuid.UUID, c Client) error {
	if err := s.sendLogout(ctx, use, userID); err != nil {
		return err
	}
	s.audit(ctx, userID, "APP_DISCONNECTED", c, map[string]string{"app": use.App, "app_id": use.AppID})
	return nil
}

func (s *Service) DisconnectApp(ctx context.Context, id string, userID uuid.UUID, c Client) error {
	if err := s.limit(ctx, "app-logout:"+userID.String(), 30, time.Hour); err != nil {
		return err
	}
	uses, err := s.MyApps(ctx, userID)
	if err != nil {
		return err
	}
	for _, use := range uses {
		if use.Connected && use.AppID == id {
			// Fechar a página no meio não pode deixar o app avisado e a saída sem anotar.
			err := s.disconnect(context.WithoutCancel(ctx), use, userID, c)
			var expected *Error
			if errors.As(err, &expected) {
				log.Printf("app %s não desconectou: %v", use.App, err)
				return expected
			}
			return err
		}
	}
	return errAppUse
}

// disconnectAll avisa todos os apps sem segurar a resposta. O que falhar continua na lista como conectado.
func (s *Service) disconnectAll(ctx context.Context, userID uuid.UUID, c Client) {
	ctx = context.WithoutCancel(ctx)
	uses, err := s.MyApps(ctx, userID)
	if err != nil {
		log.Printf("apps não avisados da saída geral: %v", err)
		return
	}
	for _, use := range uses {
		if !use.Connected {
			continue
		}
		go func() {
			err := s.disconnect(ctx, use, userID, c)
			if errors.Is(err, errAppOffline) { // a primeira tentativa às vezes só acorda o app
				err = s.disconnect(ctx, use, userID, c)
			}
			if err != nil {
				log.Printf("app %s não desconectou na saída geral: %v", use.App, err)
			}
		}()
	}
}
