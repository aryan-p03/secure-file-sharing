package models

import (
	"time"

	"github.com/google/uuid"
)

type Share struct {
	ID           uuid.UUID
	UserID       uuid.UUID  // foreign key to User.ID
	FileID       *uuid.UUID // foreign key to File.ID
	FolderID     *uuid.UUID // foreign key to Folder.ID
	EncryptedKey string     // AES Key encrypted with recipient's public key
	SharedAt     time.Time
}
