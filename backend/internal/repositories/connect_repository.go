package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConnectRepository struct{ DB *pgxpool.Pool }

type ConnectRequest struct {
	ID            uuid.UUID
	Code          string
	Name          string
	Description   string
	RedirectURIs  []string
	Confidential  bool
	Status        string
	ApplicationID *uuid.UUID
	ExpiresAt     time.Time
}

const connectColumns = `id, code, name, description, redirect_uris, confidential, status, application_id, expires_at`

func (r *ConnectRepository) Create(ctx context.Context, pollHash []byte, c ConnectRequest) error {
	if _, err := r.DB.Exec(ctx, `DELETE FROM connect_requests WHERE expires_at < NOW()`); err != nil {
		return err
	}
	_, err := r.DB.Exec(ctx, `INSERT INTO connect_requests (id, poll_hash, code, name, description, redirect_uris, confidential, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		c.ID, pollHash, c.Code, c.Name, c.Description, c.RedirectURIs, c.Confidential, c.ExpiresAt)
	return translate(err)
}

func (r *ConnectRepository) one(ctx context.Context, where string, arg any) (*ConnectRequest, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+connectColumns+` FROM connect_requests WHERE `+where+` AND expires_at > NOW()`, arg)
	if err != nil {
		return nil, err
	}
	c, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[ConnectRequest])
	if err != nil {
		return nil, translate(err)
	}
	return &c, nil
}

func (r *ConnectRepository) ByCode(ctx context.Context, code string) (*ConnectRequest, error) {
	return r.one(ctx, "code = $1", code)
}

func (r *ConnectRepository) ByPollHash(ctx context.Context, hash []byte) (*ConnectRequest, error) {
	return r.one(ctx, "poll_hash = $1", hash)
}

// Decide só muda um pedido ainda pendente: dois cliques não criam duas aplicações.
func (r *ConnectRepository) Decide(ctx context.Context, id uuid.UUID, status string, appID *uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `UPDATE connect_requests SET status = $2, application_id = $3
		WHERE id = $1 AND status = 'pending' AND expires_at > NOW()`, id, status, appID))
}

// Delete devolve se apagou: só quem apagou entrega a chave.
func (r *ConnectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `DELETE FROM connect_requests WHERE id = $1`, id))
}

// CanManageApps: o dono do Sentinel é quem já tem aplicações. Sem nenhuma ainda, a primeira pessoa a criar vira o dono.
func (r *OAuthRepository) CanManageApps(ctx context.Context, userID uuid.UUID) (bool, error) {
	var ok bool
	err := r.DB.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM applications)
		OR EXISTS (SELECT 1 FROM applications WHERE owner_id = $1)`, userID).Scan(&ok)
	return ok, err
}
