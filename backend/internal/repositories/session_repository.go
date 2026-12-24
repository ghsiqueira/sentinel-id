package repositories

import (
	"context"
	"sentinel-id/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository struct{ DB *pgxpool.Pool }

func (r *SessionRepository) Create(ctx context.Context, s models.Session, refreshHash []byte) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO sessions (id, user_id, refresh_hash, device_info, ip_address, location, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, s.ID, s.UserID, refreshHash, s.DeviceInfo, s.IPAddress, s.Location, s.ExpiresAt)
	return err
}

func (r *SessionRepository) Active(ctx context.Context, id, userID uuid.UUID) (bool, error) {
	var ok bool
	err := r.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sessions WHERE id = $1 AND user_id = $2 AND expires_at > NOW())`, id, userID).Scan(&ok)
	return ok, err
}

// Rotate troca o refresh token atomicamente: o antigo só funciona uma vez.
func (r *SessionRepository) Rotate(ctx context.Context, oldHash, newHash []byte, expires time.Time) (id, userID uuid.UUID, err error) {
	err = translate(r.DB.QueryRow(ctx, `UPDATE sessions
		SET refresh_hash = $2, previous_refresh_hash = $1, last_used_at = NOW(), expires_at = $3
		WHERE refresh_hash = $1 AND expires_at > NOW() RETURNING id, user_id`, oldHash, newHash, expires).Scan(&id, &userID))
	return
}

// RevokeReused derruba a sessão cujo refresh token já trocado foi apresentado de novo.
func (r *SessionRepository) RevokeReused(ctx context.Context, hash []byte) (userID uuid.UUID, err error) {
	err = translate(r.DB.QueryRow(ctx, `DELETE FROM sessions WHERE previous_refresh_hash = $1 RETURNING user_id`, hash).Scan(&userID))
	return
}

func (r *SessionRepository) RevokeByRefresh(ctx context.Context, hash []byte) (userID uuid.UUID, err error) {
	err = translate(r.DB.QueryRow(ctx, `DELETE FROM sessions WHERE refresh_hash = $1 RETURNING user_id`, hash).Scan(&userID))
	return
}

func (r *SessionRepository) RevokeByID(ctx context.Context, id, userID uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `DELETE FROM sessions WHERE id = $1 AND user_id = $2`, id, userID))
}

// RevokeAll também descarta logins já aprovados mas ainda não concluídos.
func (r *SessionRepository) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		return revokeAll(ctx, tx, userID)
	})
}

func revokeAll(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM login_requests WHERE user_id = $1`, userID); err != nil {
		return err
	}
	// Sem sessão, o celular não deve mais receber avisos; ele se registra de novo ao entrar.
	if _, err := tx.Exec(ctx, `UPDATE trusted_devices SET push_token = NULL WHERE user_id = $1`, userID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}

func (r *SessionRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Session, error) {
	rows, err := r.DB.Query(ctx, `SELECT id, user_id, device_info, ip_address, location, created_at, last_used_at, expires_at
		FROM sessions WHERE user_id = $1 AND expires_at > NOW() ORDER BY last_used_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Session])
}

// Location é de onde a sessão entrou; vazio se ela não existe mais.
func (r *SessionRepository) Location(ctx context.Context, id uuid.UUID) string {
	var location string
	_ = r.DB.QueryRow(ctx, `SELECT location FROM sessions WHERE id = $1`, id).Scan(&location)
	return location
}
