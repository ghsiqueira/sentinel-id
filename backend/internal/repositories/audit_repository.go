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
func (r *AuditRepository) AppUses(ctx context.Context, userID uuid.UUID) ([]models.AppUse, error) {
	rows, err := r.DB.Query(ctx, `SELECT details->>'app', COUNT(*), MIN(created_at), MAX(created_at),
		COALESCE((ARRAY_AGG(details->>'location' ORDER BY created_at DESC))[1], ''),
		COALESCE((ARRAY_AGG(user_agent ORDER BY created_at DESC))[1], ''),
		COALESCE((ARRAY_AGG(ip_address ORDER BY created_at DESC))[1], '')
		FROM audit_logs WHERE user_id = $1 AND action = 'APP_AUTHORIZED' AND details->>'app' IS NOT NULL
		GROUP BY details->>'app' ORDER BY MAX(created_at) DESC`, userID)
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
