package models

import (
	"time"

	"github.com/google/uuid"
)

type UserFile struct {
	UserID           uuid.UUID // foreign key to User.ID
	FileID           uuid.UUID // foreign key to File.ID
	EncryptedFileKey string    // AES Key encrypted with recipient's public key
	SharedAt         time.Time
}
