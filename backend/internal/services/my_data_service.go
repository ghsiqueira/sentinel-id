package services

import (
	"context"
	"time"

	"sentinel-id/internal/models"

	"github.com/google/uuid"
)

// MyApps diz em quais apps a pessoa entrou com o Sentinel, quando e de onde.
func (s *Service) MyApps(ctx context.Context, userID uuid.UUID) ([]models.AppUse, error) {
	uses, err := s.Repo.Audit.AppUses(ctx, userID)
	if uses == nil {
		uses = []models.AppUse{}
	}
	return uses, err
}

// MyData é tudo que o Sentinel guarda sobre a pessoa, sem senhas nem segredos.
type MyData struct {
	ExportedAt   time.Time         `json:"exported_at"`
	Profile      map[string]any    `json:"profile"`
	Sessions     []models.Session  `json:"sessions"`
	Passkeys     []models.Passkey  `json:"passkeys"`
	Apps         []models.AppUse   `json:"apps"`
	History      []models.AuditLog `json:"history"`
	Applications []map[string]any  `json:"applications_you_own"`
}

func (s *Service) Export(ctx context.Context, userID uuid.UUID) (*MyData, error) {
	user, err := s.Repo.Users.ByID(ctx, userID)
	if err != nil {
		return nil, orNotFound(err, errSession)
	}
	out := &MyData{ExportedAt: time.Now().UTC(), Profile: map[string]any{
		"id": user.ID, "full_name": user.FullName, "email": user.Email, "cpf": user.CPF,
		"mfa_enabled": user.MFAEnabled, "created_at": user.CreatedAt,
	}}
	if out.Sessions, err = s.Repo.Sessions.ListByUser(ctx, userID); err != nil {
		return nil, err
	}
	if out.Passkeys, err = s.Repo.Passkeys.ListByUser(ctx, userID); err != nil {
		return nil, err
	}
	if out.Apps, err = s.MyApps(ctx, userID); err != nil {
		return nil, err
	}
	if out.History, err = s.Repo.Audit.AllByUser(ctx, userID); err != nil {
		return nil, err
	}
	apps, err := s.Repo.OAuth.ListApps(ctx, userID)
	if err != nil {
		return nil, err
	}
	out.Applications = []map[string]any{}
	for _, a := range apps {
		out.Applications = append(out.Applications, map[string]any{
			"name": a.Name, "client_id": a.ClientID, "redirect_uris": a.RedirectURIs, "created_at": a.CreatedAt})
	}
	return out, nil
}
