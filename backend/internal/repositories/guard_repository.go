package repositories

import (
	"context"

	"sentinel-id/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GuardRepository struct{ DB *pgxpool.Pool }

// Latest é a versão mais nova, sem o arquivo.
func (r *GuardRepository) Latest(ctx context.Context) (*models.GuardRelease, error) {
	rows, err := r.DB.Query(ctx, `SELECT code, version, notes, sha256, size FROM guard_releases ORDER BY code DESC LIMIT 1`)
	if err != nil {
		return nil, err
	}
	release, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByPos[models.GuardRelease])
	return release, translate(err)
}

func (r *GuardRepository) APK(ctx context.Context, code int) ([]byte, error) {
	var apk []byte
	err := r.DB.QueryRow(ctx, `SELECT apk FROM guard_releases WHERE code = $1`, code).Scan(&apk)
	return apk, translate(err)
}

// Publish guarda a versão e apaga as mais antigas.
func (r *GuardRepository) Publish(ctx context.Context, g models.GuardRelease, apk []byte) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO guard_releases (code, version, notes, sha256, size, apk) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (code) DO UPDATE SET version = $2, notes = $3, sha256 = $4, size = $5, apk = $6, created_at = NOW()`,
		g.Code, g.Version, g.Notes, g.SHA256, g.Size, apk); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM guard_releases WHERE code < $1`, g.Code); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
