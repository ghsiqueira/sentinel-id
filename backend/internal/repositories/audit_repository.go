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
	rows, err := r.DB.Query(ctx, `SELECT id, user_id, action, COALESCE(ip_address, ''), COALESCE(user_agent, ''),
		COALESCE(details::text, '{}'), created_at
		FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AuditLog])
}
