package models

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID // foreign key to User.ID
	FileName    string
	ObjectName  string // MinIO object name (UUID)
	FileHash    string // SHA256 hash of the file
	SizeInBytes int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Deleted     bool
	DeletedAt   *time.Time
}
