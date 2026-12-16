package models

import (
	"encoding/base64"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

type Passkey struct {
	ID         PasskeyID           `json:"id" swaggertype:"string"`
	UserID     uuid.UUID           `json:"-"`
	Name       string              `json:"name"`
	Credential webauthn.Credential `json:"-"`
	CreatedAt  time.Time           `json:"created_at"`
	LastUsedAt *time.Time          `json:"last_used_at"`
}

// PasskeyID viaja em base64url para caber num endereço.
type PasskeyID []byte

func (id PasskeyID) MarshalText() ([]byte, error) {
	return []byte(base64.RawURLEncoding.EncodeToString(id)), nil
}
