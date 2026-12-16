package repositories

import (
	"context"
	"sentinel-id/internal/models"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PasskeyRepository struct{ DB *pgxpool.Pool }

func (r *PasskeyRepository) Create(ctx context.Context, p models.Passkey) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO passkeys (id, user_id, name, credential) VALUES ($1, $2, $3, $4)`,
		[]byte(p.ID), p.UserID, p.Name, p.Credential)
	return translate(err)
}

func (r *PasskeyRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Passkey, error) {
	rows, err := r.DB.Query(ctx, `SELECT id, user_id, name, credential, created_at, last_used_at
		FROM passkeys WHERE user_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Passkey])
}

// Use grava o contador novo; falha se a passkey foi removida durante o login.
func (r *PasskeyRepository) Use(ctx context.Context, userID uuid.UUID, c *webauthn.Credential) error {
	return affected(r.DB.Exec(ctx, `UPDATE passkeys SET credential = $3, last_used_at = NOW() WHERE id = $1 AND user_id = $2`, c.ID, userID, c))
}

func (r *PasskeyRepository) Delete(ctx context.Context, userID uuid.UUID, id []byte) (name string, err error) {
	err = translate(r.DB.QueryRow(ctx, `DELETE FROM passkeys WHERE id = $1 AND user_id = $2 RETURNING name`, id, userID).Scan(&name))
	return
}

// StartCeremony guarda o desafio e aproveita para descartar os vencidos.
func (r *PasskeyRepository) StartCeremony(ctx context.Context, id uuid.UUID, userID *uuid.UUID, session *webauthn.SessionData, expires time.Time) error {
	if _, err := r.DB.Exec(ctx, `DELETE FROM passkey_ceremonies WHERE expires_at < NOW()`); err != nil {
		return err
	}
	_, err := r.DB.Exec(ctx, `INSERT INTO passkey_ceremonies (id, user_id, session, expires_at) VALUES ($1, $2, $3, $4)`, id, userID, session, expires)
	return err
}

// TakeCeremony consome o desafio: cada um vale uma única resposta, e só para quem o pediu.
func (r *PasskeyRepository) TakeCeremony(ctx context.Context, id uuid.UUID, userID *uuid.UUID) (*webauthn.SessionData, error) {
	var session webauthn.SessionData
	err := r.DB.QueryRow(ctx, `DELETE FROM passkey_ceremonies
		WHERE id = $1 AND user_id IS NOT DISTINCT FROM $2 AND expires_at > NOW() RETURNING session`, id, userID).Scan(&session)
	if err != nil {
		return nil, translate(err)
	}
	return &session, nil
}
