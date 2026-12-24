package repositories

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("registro não encontrado")
	ErrDuplicate = errors.New("registro duplicado")
)

type Repositories struct {
	Users          *UserRepository
	Sessions       *SessionRepository
	Audit          *AuditRepository
	LoginRequests  *LoginRequestRepository
	OAuth          *OAuthRepository
	Connect        *ConnectRepository
	PasswordResets *PasswordResetRepository
	Passkeys       *PasskeyRepository
	Guard          *GuardRepository
}

func New(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		Users: &UserRepository{db}, Sessions: &SessionRepository{db}, Audit: &AuditRepository{db},
		LoginRequests: &LoginRequestRepository{db}, OAuth: &OAuthRepository{db}, Connect: &ConnectRepository{db}, PasswordResets: &PasswordResetRepository{db},
		Passkeys: &PasskeyRepository{db}, Guard: &GuardRepository{db},
	}
}

func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicate
	}
	return err
}

// affected transforma "nenhuma linha alterada" em ErrNotFound.
func affected(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return translate(err)
}
