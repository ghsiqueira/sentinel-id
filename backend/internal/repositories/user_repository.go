package repositories

import (
	"context"
	"sentinel-id/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct{ DB *pgxpool.Pool }

const userColumns = `id, full_name, email, cpf, password_hash, COALESCE(mfa_enabled, FALSE), totp_secret, created_at`

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.FullName, &u.Email, &u.CPF, &u.PasswordHash, &u.MFAEnabled, &u.TOTPSecret, &u.CreatedAt)
	if err != nil {
		return nil, translate(err)
	}
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	err := r.DB.QueryRow(ctx,
		`INSERT INTO users (full_name, email, cpf, password_hash)
		 SELECT $1, $2::text, $3, $4 WHERE NOT EXISTS (SELECT 1 FROM users WHERE LOWER(email) = LOWER($2::text))
		 RETURNING id, created_at`,
		u.FullName, u.Email, u.CPF, u.PasswordHash).Scan(&u.ID, &u.CreatedAt)
	if err = translate(err); err == ErrNotFound {
		return ErrDuplicate
	}
	return err
}

func (r *UserRepository) ByEmail(ctx context.Context, email string) (*models.User, error) {
	return scanUser(r.DB.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE LOWER(email) = LOWER($1)`, email))
}

func (r *UserRepository) ByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return scanUser(r.DB.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (r *UserRepository) SetTrustedDevice(ctx context.Context, userID uuid.UUID, name string, key []byte) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO trusted_devices (user_id, name, public_key) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET name = $2, public_key = $3, created_at = NOW(), push_token = NULL`, userID, name, key)
	return err
}

func (r *UserRepository) TrustedDevice(ctx context.Context, userID uuid.UUID) (*models.TrustedDevice, error) {
	var d models.TrustedDevice
	err := r.DB.QueryRow(ctx, `SELECT name, public_key, created_at FROM trusted_devices WHERE user_id = $1`, userID).
		Scan(&d.Name, &d.PublicKey, &d.CreatedAt)
	if err != nil {
		return nil, translate(err)
	}
	return &d, nil
}

func (r *UserRepository) SetPushToken(ctx context.Context, userID uuid.UUID, token string) error {
	return affected(r.DB.Exec(ctx, `UPDATE trusted_devices SET push_token = $2 WHERE user_id = $1`, userID, token))
}

func (r *UserRepository) PushToken(ctx context.Context, userID uuid.UUID) (token string, err error) {
	err = translate(r.DB.QueryRow(ctx, `SELECT push_token FROM trusted_devices WHERE user_id = $1 AND push_token IS NOT NULL`, userID).Scan(&token))
	return
}

// ForgetPushToken só apaga o token que falhou, nunca um que o app tenha acabado de registrar.
func (r *UserRepository) ForgetPushToken(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := r.DB.Exec(ctx, `UPDATE trusted_devices SET push_token = NULL WHERE user_id = $1 AND push_token = $2`, userID, token)
	return err
}

func (r *UserRepository) RemoveTrustedDevice(ctx context.Context, userID uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `DELETE FROM trusted_devices WHERE user_id = $1`, userID))
}

// SetPendingTOTP guarda o segredo sem ligar o MFA; falha se ele já estiver ligado.
func (r *UserRepository) SetPendingTOTP(ctx context.Context, userID uuid.UUID, sealed string) error {
	return affected(r.DB.Exec(ctx, `UPDATE users SET totp_secret = $2, totp_last_step = 0, updated_at = NOW()
		WHERE id = $1 AND mfa_enabled IS NOT TRUE`, userID, sealed))
}

// UseTOTPStep marca o passo como usado; falha se ele (ou um posterior) já foi.
func (r *UserRepository) UseTOTPStep(ctx context.Context, userID uuid.UUID, step int64) error {
	return affected(r.DB.Exec(ctx, `UPDATE users SET totp_last_step = $2 WHERE id = $1 AND totp_last_step < $2`, userID, step))
}

func (r *UserRepository) EnableMFA(ctx context.Context, userID uuid.UUID, codeHashes [][]byte) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		if err := affected(tx.Exec(ctx, `UPDATE users SET mfa_enabled = TRUE, updated_at = NOW()
			WHERE id = $1 AND mfa_enabled IS NOT TRUE`, userID)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id = $1`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO recovery_codes (user_id, code_hash) SELECT $1, UNNEST($2::bytea[])`, userID, codeHashes)
		return err
	})
}

func (r *UserRepository) DisableMFA(ctx context.Context, userID uuid.UUID) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET mfa_enabled = FALSE, totp_secret = NULL, updated_at = NOW() WHERE id = $1`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id = $1`, userID)
		return err
	})
}

func (r *UserRepository) UseRecoveryCode(ctx context.Context, userID uuid.UUID, hash []byte) error {
	return affected(r.DB.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id = $1 AND code_hash = $2`, userID, hash))
}
