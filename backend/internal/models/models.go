package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	FullName     string
	Email        string
	CPF          string
	PasswordHash string
	MFAEnabled   bool
	TOTPSecret   *string // cifrado
	CreatedAt    time.Time
}

type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	DeviceInfo string
	IPAddress  string
	Location   string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
}

type TrustedDevice struct {
	Name      string    `json:"name"`
	PublicKey []byte    `json:"public_key"`
	CreatedAt time.Time `json:"created_at"`
}

type AuditLog struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Action    string    `json:"action"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	KindQR     = "QR"
	KindPrompt = "PROMPT"

	StatusPending  = "PENDING"
	StatusApproved = "APPROVED"
	StatusRejected = "REJECTED"
	StatusUsed     = "USED"
)

// LoginRequest é um login sem senha (QR ou aviso no celular) à espera de aprovação.
type LoginRequest struct {
	ID         uuid.UUID  `json:"request_id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	UserID     *uuid.UUID `json:"-"`
	PollHash   []byte     `json:"-"`
	Challenge  string     `json:"challenge"`
	DeviceInfo string     `json:"device_info"`
	IPAddress  string     `json:"ip_address"`
	Location   string     `json:"location"`
	ExpiresAt  time.Time  `json:"expires_at"`
}

// AppUse resume as entradas de alguém num app pelo "Entrar com Sentinel ID".
type AppUse struct {
	AppID        string    `json:"app_id"` // vazio se a aplicação já foi excluída
	App          string    `json:"app"`
	Logins       int       `json:"logins"`
	FirstAt      time.Time `json:"first_at"`
	LastAt       time.Time `json:"last_at"`
	Location     string    `json:"location"`
	UserAgent    string    `json:"user_agent"`
	IPAddress    string    `json:"ip_address"`
	Connected    bool      `json:"connected"` // entrou e não foi desconectada pelo Sentinel depois disso
	ClientID     string    `json:"-"`
	RedirectURIs []string  `json:"-"`
	URL          string    `json:"url" db:"-"`
}

// GuardRelease é uma versão do app Sentinel Guard para baixar pelo próprio app.
type GuardRelease struct {
	Code    int    `json:"code"`
	Version string `json:"version"`
	Notes   string `json:"notes"`
	SHA256  string `json:"sha256"`
	Size    int    `json:"size"`
}
