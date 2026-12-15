package repositories

import (
	"context"
	"sentinel-id/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginRequestRepository struct{ DB *pgxpool.Pool }

const loginRequestColumns = `id, kind, status, user_id, poll_hash, challenge, device_info, ip_address, location, expires_at`

func scanLoginRequest(row pgx.Row) (*models.LoginRequest, error) {
	var q models.LoginRequest
	err := row.Scan(&q.ID, &q.Kind, &q.Status, &q.UserID, &q.PollHash, &q.Challenge, &q.DeviceInfo, &q.IPAddress, &q.Location, &q.ExpiresAt)
	if err != nil {
		return nil, translate(err)
	}
	return &q, nil
}

func (r *LoginRequestRepository) Create(ctx context.Context, q models.LoginRequest) error {
	// Aproveita para limpar o que venceu, já que nada mais usa essas linhas.
	if _, err := r.DB.Exec(ctx, `DELETE FROM login_requests WHERE expires_at < NOW() - INTERVAL '1 hour'`); err != nil {
		return err
	}
	_, err := r.DB.Exec(ctx, `INSERT INTO login_requests (`+loginRequestColumns+`) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		q.ID, q.Kind, q.Status, q.UserID, q.PollHash, q.Challenge, q.DeviceInfo, q.IPAddress, q.Location, q.ExpiresAt)
	return err
}

// visible: QR pendente é de quem escanear; aviso no celular só do dono da conta.
const visible = ` status = 'PENDING' AND expires_at > NOW() AND (user_id = $2 OR (kind = 'QR' AND user_id IS NULL))`

func (r *LoginRequestRepository) Pending(ctx context.Context, id, userID uuid.UUID) (*models.LoginRequest, error) {
	return scanLoginRequest(r.DB.QueryRow(ctx, `SELECT `+loginRequestColumns+` FROM login_requests WHERE id = $1 AND`+visible, id, userID))
}

func (r *LoginRequestRepository) NextPrompt(ctx context.Context, userID uuid.UUID) (*models.LoginRequest, error) {
	return scanLoginRequest(r.DB.QueryRow(ctx, `SELECT `+loginRequestColumns+` FROM login_requests
		WHERE user_id = $1 AND kind = 'PROMPT' AND status = 'PENDING' AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1`, userID))
}

func (r *LoginRequestRepository) Decide(ctx context.Context, id, userID uuid.UUID, status string) error {
	return affected(r.DB.Exec(ctx, `UPDATE login_requests SET status = $3, user_id = $2 WHERE id = $1 AND`+visible, id, userID, status))
}

func (r *LoginRequestRepository) ForPoll(ctx context.Context, id uuid.UUID, pollHash []byte) (*models.LoginRequest, error) {
	return scanLoginRequest(r.DB.QueryRow(ctx, `SELECT `+loginRequestColumns+` FROM login_requests
		WHERE id = $1 AND poll_hash = $2 AND expires_at > NOW()`, id, pollHash))
}

// Claim conclui um pedido aprovado; só uma chamada concorrente consegue.
func (r *LoginRequestRepository) Claim(ctx context.Context, id uuid.UUID) error {
	return affected(r.DB.Exec(ctx, `UPDATE login_requests SET status = 'USED' WHERE id = $1 AND status = 'APPROVED'`, id))
}
