package models

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID                uuid.UUID
	OwnerID           uuid.UUID // foreign key to User.ID
	EncryptedFileName string    // Encrypted with AES key for the file
	ObjectName        string    // MinIO object name (UUID)
	FileHash          string    // SHA256 hash of the encrypted file
	SizeInBytes       int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Deleted           bool
	DeletedAt         *time.Time
}
