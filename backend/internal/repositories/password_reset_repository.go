package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PasswordResetRepository struct{ DB *pgxpool.Pool }

func (r *PasswordResetRepository) Save(ctx context.Context, userID uuid.UUID, tokenHash []byte, expires time.Time) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO password_resets (user_id, token_hash, expires_at) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET token_hash = $2, expires_at = $3`, userID, tokenHash, expires)
	return err
}

// Complete consome o token, troca a senha e encerra todos os acessos, tudo ou nada.
func (r *PasswordResetRepository) Complete(ctx context.Context, tokenHash []byte, passwordHash string) (userID uuid.UUID, err error) {
	err = pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `DELETE FROM password_resets WHERE token_hash = $1 AND expires_at > NOW() RETURNING user_id`,
			tokenHash).Scan(&userID); err != nil {
			return translate(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash); err != nil {
			return err
		}
		return revokeAll(ctx, tx, userID)
	})
	return
}
