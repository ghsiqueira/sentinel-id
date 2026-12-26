package repositories

import (
	"context"
	"sentinel-id/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository struct{ DB *pgxpool.Pool }

func (r *AuditRepository) Create(ctx context.Context, l models.AuditLog) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO audit_logs (id, user_id, action, ip_address, user_agent, details)
		VALUES ($1, $2, $3, $4, $5, $6)`, l.ID, l.UserID, l.Action, l.IPAddress, l.UserAgent, l.Details)
	return err
}

func (r *AuditRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.AuditLog, error) {
	return r.list(ctx, userID, 50)
}

// AllByUser é o histórico inteiro, para a pessoa baixar os próprios dados.
func (r *AuditRepository) AllByUser(ctx context.Context, userID uuid.UUID) ([]models.AuditLog, error) {
	return r.list(ctx, userID, 100000)
}

func (r *AuditRepository) list(ctx context.Context, userID uuid.UUID, limit int) ([]models.AuditLog, error) {
	rows, err := r.DB.Query(ctx, `SELECT id, user_id, action, COALESCE(ip_address, ''), COALESCE(user_agent, ''),
		COALESCE(details::text, '{}'), created_at
		FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AuditLog])
}

// AppUses agrupa os logins em apps (APP_AUTHORIZED) por app, com o último lugar e aparelho.
// Os registros antigos não têm app_id: neles o app é achado pelo nome.
func (r *AuditRepository) AppUses(ctx context.Context, userID uuid.UUID) ([]models.AppUse, error) {
	rows, err := r.DB.Query(ctx, `WITH events AS (
			SELECT l.action, l.created_at, l.user_agent, l.ip_address, l.details->>'location' AS location, l.details->>'app' AS app,
				COALESCE(l.details->>'app_id', (SELECT a.id::text FROM applications a
					WHERE a.name = l.details->>'app' ORDER BY a.created_at DESC LIMIT 1), '') AS app_id
			FROM audit_logs l WHERE l.user_id = $1 AND l.action IN ('APP_AUTHORIZED', 'APP_DISCONNECTED') AND l.details->>'app' IS NOT NULL
		), uses AS (
			SELECT app_id, app, COUNT(*) AS logins, MIN(created_at) AS first_at, MAX(created_at) AS last_at,
				COALESCE((ARRAY_AGG(location ORDER BY created_at DESC))[1], '') AS location,
				COALESCE((ARRAY_AGG(user_agent ORDER BY created_at DESC))[1], '') AS user_agent,
				COALESCE((ARRAY_AGG(ip_address ORDER BY created_at DESC))[1], '') AS ip_address
			FROM events WHERE action = 'APP_AUTHORIZED' GROUP BY app_id, app
		)
		SELECT COALESCE(a.id::text, ''), u.app, u.logins, u.first_at, u.last_at, u.location, u.user_agent, u.ip_address,
			a.id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM events e
				WHERE e.action = 'APP_DISCONNECTED' AND e.app_id = u.app_id AND e.created_at > u.last_at),
			COALESCE(a.client_id, ''), COALESCE(a.redirect_uris, '{}')
		FROM uses u LEFT JOIN applications a ON a.id::text = u.app_id ORDER BY u.last_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AppUse])
}

// KnownLogin diz se a conta já entrou deste aparelho e deste lugar nos últimos 180 dias.
// baseline é falso enquanto não há nenhum login com aparelho anotado (conta nova, ou logo depois de ligar o aviso):
// sem com o que comparar, não avisa.
func (r *AuditRepository) KnownLogin(ctx context.Context, userID uuid.UUID, device, location string) (known, baseline bool, err error) {
	err = r.DB.QueryRow(ctx, `SELECT
		COALESCE(BOOL_OR(details->>'device' = $2 AND details->>'location' = $3), false),
		COUNT(*) FILTER (WHERE details ? 'device') > 0
		FROM audit_logs WHERE user_id = $1 AND action LIKE 'LOGIN%SUCCESS' AND created_at > NOW() - INTERVAL '180 days'`,
		userID, device, location).Scan(&known, &baseline)
	return known, baseline, err
}
