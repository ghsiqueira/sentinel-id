package models

import (
	"time"

	"github.com/google/uuid"
)

// Application é um cliente OAuth 2.0 / OpenID Connect ("Entrar com Sentinel ID").
type Application struct {
	ID           uuid.UUID `json:"id"`
	OwnerID      uuid.UUID `json:"-"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	ClientID     string    `json:"client_id"`
	SecretHash   []byte    `json:"-"`
	Confidential bool      `json:"confidential"`
	RedirectURIs []string  `json:"redirect_uris"`
	CreatedAt    time.Time `json:"created_at"`
}

type AuthorizationCode struct {
	ApplicationID uuid.UUID
	SessionID     uuid.UUID
	UserID        uuid.UUID
	RedirectURI   string
	Scope         string
	Nonce         string
	CodeChallenge string
	ExpiresAt     time.Time
}
