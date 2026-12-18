package services

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/http"
	"net/url"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"time"

	"github.com/google/uuid"
)

// Conectar app com um clique, parecido com o login de TV: o projeto pede, o dono aprova no Sentinel
// e o projeto busca a chave com um token que só ele conhece.

const connectTTL = 10 * time.Minute

var (
	errNotOwner      = fail(http.StatusForbidden, "not_owner", "Só o dono do Sentinel ID cadastra aplicações")
	errConnect       = fail(http.StatusNotFound, "expired_token", "Pedido de conexão não encontrado ou vencido")
	errConnectDenied = fail(http.StatusForbidden, "access_denied", "O dono recusou a conexão")
)

func (s *Service) requireOwner(ctx context.Context, userID uuid.UUID) error {
	ok, err := s.Repo.OAuth.CanManageApps(ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return errNotOwner
	}
	return nil
}

func (s *Service) CanManageApps(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.Repo.OAuth.CanManageApps(ctx, userID)
}

type ConnectStart struct {
	Request    string `json:"request"` // guarde: é com ele que a chave é buscada
	Code       string `json:"code"`
	ApproveURL string `json:"approve_url"`
	ExpiresIn  int    `json:"expires_in"`
	Interval   int    `json:"interval"`
}

// Sem letras que se confundem (0/O, 1/I).
const codeLetters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func connectCode() string {
	out := make([]byte, 8)
	for i := range out {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeLetters))))
		out[i] = codeLetters[n.Int64()]
	}
	return string(out)
}

func (s *Service) StartConnect(ctx context.Context, in AppInput, c Client) (*ConnectStart, error) {
	if err := s.limit(ctx, "connect:"+c.IP, 10, time.Hour); err != nil {
		return nil, err
	}
	if err := checkRedirects(in.RedirectURIs); err != nil {
		return nil, err
	}
	token, code := security.RandomToken(), connectCode()
	err := s.Repo.Connect.Create(ctx, security.Hash(token), repositories.ConnectRequest{
		ID: uuid.New(), Code: code, Name: in.Name, Description: in.Description, RedirectURIs: in.RedirectURIs,
		Confidential: in.Confidential, ExpiresAt: time.Now().Add(connectTTL),
	})
	if err != nil {
		return nil, err
	}
	return &ConnectStart{token, code, s.WebURL + "/connect?code=" + code, int(connectTTL.Seconds()), 3}, nil
}

type ConnectInfo struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	RedirectHosts []string `json:"redirect_hosts"`
	Status        string   `json:"status"`
}

func (s *Service) ConnectInfo(ctx context.Context, code string, userID uuid.UUID) (*ConnectInfo, error) {
	if err := s.requireOwner(ctx, userID); err != nil {
		return nil, err
	}
	req, err := s.Repo.Connect.ByCode(ctx, code)
	if err != nil {
		return nil, orNotFound(err, errConnect)
	}
	hosts := []string{}
	for _, uri := range req.RedirectURIs {
		if u, err := url.Parse(uri); err == nil {
			hosts = append(hosts, u.Host)
		}
	}
	return &ConnectInfo{req.Name, req.Description, hosts, req.Status}, nil
}

func (s *Service) DecideConnect(ctx context.Context, code string, approved bool, userID uuid.UUID, c Client) error {
	if err := s.requireOwner(ctx, userID); err != nil {
		return err
	}
	req, err := s.Repo.Connect.ByCode(ctx, code)
	if err != nil {
		return orNotFound(err, errConnect)
	}
	if req.Status != "pending" {
		return errConnect
	}
	if !approved {
		return orNotFound(s.Repo.Connect.Decide(ctx, req.ID, "denied", nil), errConnect)
	}
	app, err := s.CreateApp(ctx, userID, AppInput{req.Name, req.Description, req.RedirectURIs, req.Confidential}, c)
	if err != nil {
		return err
	}
	if err := s.Repo.Connect.Decide(ctx, req.ID, "approved", &app.ID); err != nil {
		s.Repo.OAuth.DeleteApp(ctx, app.ID, userID) // outro clique chegou antes
		return orNotFound(err, errConnect)
	}
	return nil
}

type ConnectResult struct {
	Status       string `json:"status"`
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
}

// PollConnect entrega a chave uma vez só. O segredo nunca fica guardado: é gerado aqui, na entrega.
func (s *Service) PollConnect(ctx context.Context, token string) (*ConnectResult, error) {
	req, err := s.Repo.Connect.ByPollHash(ctx, security.Hash(token))
	if err != nil {
		return nil, orNotFound(err, errConnect)
	}
	switch req.Status {
	case "pending":
		return &ConnectResult{Status: "pending"}, nil
	case "denied":
		s.Repo.Connect.Delete(ctx, req.ID)
		return nil, errConnectDenied
	}
	if err := s.Repo.Connect.Delete(ctx, req.ID); err != nil {
		return nil, orNotFound(err, errConnect)
	}
	app, err := s.Repo.OAuth.AppByID(ctx, *req.ApplicationID)
	if err != nil {
		return nil, orNotFound(err, errConnect)
	}
	out := &ConnectResult{Status: "approved", ClientID: app.ClientID}
	if app.Confidential {
		out.ClientSecret = security.RandomToken()
		if err := s.Repo.OAuth.RotateSecret(ctx, app.ID, app.OwnerID, security.Hash(out.ClientSecret)); err != nil {
			return nil, err
		}
	}
	return out, nil
}
