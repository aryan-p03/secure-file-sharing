package models

import (
	"time"

	"github.com/google/uuid"
)

type Folder struct {
	ID                  uuid.UUID
	OwnerID             uuid.UUID  // foreign key to User.ID
	ParentID            *uuid.UUID // links to parent folder, null for root folders
	EncryptedFolderName string     // Encrypted with AES key for the folder
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Deleted             bool
	DeletedAt           *time.Time
}
