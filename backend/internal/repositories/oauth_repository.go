package repositories

import (
	"context"
	"sentinel-id/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OAuthRepository struct{ DB *pgxpool.Pool }

const appColumns = `id, owner_id, name, description, client_id, client_secret_hash, client_secret_hash IS NOT NULL, redirect_uris, created_at`

func (r *OAuthRepository) CreateApp(ctx context.Context, a *models.Application) error {
	return r.DB.QueryRow(ctx, `INSERT INTO applications (id, owner_id, name, description, client_id, client_secret_hash, redirect_uris)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING created_at`,
		a.ID, a.OwnerID, a.Name, a.Description, a.ClientID, a.SecretHash, a.RedirectURIs).Scan(&a.CreatedAt)
}

func (r *OAuthRepository) ListApps(ctx context.Context, ownerID uuid.UUID) ([]models.Application, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+appColumns+` FROM applications WHERE owner_id = $1 ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Application])
}

func (r *OAuthRepository) AppByClientID(ctx context.Context, clientID string) (*models.Application, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+appColumns+` FROM applications WHERE client_id = $1`, clientID)
	if err != nil {
		return nil, err
	}
	app, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[models.Application])
	if err != nil {
		return nil, translate(err)
	}
	return &app, nil
}

func (r *OAuthRepository) AppByID(ctx context.Context, id uuid.UUID) (*models.Application, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+appColumns+` FROM applications WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	app, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[models.Application])
	if err != nil {
		return nil, translate(err)
	}
	return &app, nil
}

func (r *OAuthRepository) DeleteApp(ctx context.Context, id, ownerID uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `DELETE FROM applications WHERE id = $1 AND owner_id = $2`, id, ownerID))
}

func (r *OAuthRepository) RotateSecret(ctx context.Context, id, ownerID uuid.UUID, hash []byte) error {
	return affected(r.DB.Exec(ctx, `UPDATE applications SET client_secret_hash = $3
		WHERE id = $1 AND owner_id = $2 AND client_secret_hash IS NOT NULL`, id, ownerID, hash))
}

func (r *OAuthRepository) CreateCode(ctx context.Context, hash []byte, c models.AuthorizationCode) error {
	if _, err := r.DB.Exec(ctx, `DELETE FROM authorization_codes WHERE expires_at < NOW()`); err != nil {
		return err
	}
	_, err := r.DB.Exec(ctx, `INSERT INTO authorization_codes
		(code_hash, application_id, session_id, user_id, redirect_uri, scope, nonce, code_challenge, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		hash, c.ApplicationID, c.SessionID, c.UserID, c.RedirectURI, c.Scope, c.Nonce, c.CodeChallenge, c.ExpiresAt)
	return err
}

// ConsumeCode apaga e devolve o código: cada um vale uma única troca.
func (r *OAuthRepository) ConsumeCode(ctx context.Context, hash []byte, appID uuid.UUID) (*models.AuthorizationCode, error) {
	rows, err := r.DB.Query(ctx, `DELETE FROM authorization_codes WHERE code_hash = $1 AND application_id = $2 AND expires_at > NOW()
		RETURNING application_id, session_id, user_id, redirect_uri, scope, nonce, code_challenge, expires_at`, hash, appID)
	if err != nil {
		return nil, err
	}
	code, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[models.AuthorizationCode])
	if err != nil {
		return nil, translate(err)
	}
	return &code, nil
}
