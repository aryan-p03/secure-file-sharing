package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                  uuid.UUID
	Username            string
	Email               string
	PasswordHash        string // Argon2id hashed password
	CreatedAt           time.Time
	PublicKey           string
	EncryptedPrivateKey string // encrypted with user's password
	PrivateKeySalt      string
	PrivateKeyIV        string
}
