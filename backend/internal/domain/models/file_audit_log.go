package models

import (
	"time"

	"github.com/google/uuid"
)

type FileAuditLog struct {
	ID        uuid.UUID
	UserID    uuid.UUID // foreign key to User.ID
	FileID    uuid.UUID // foreign key to File.ID
	Action    FileAction
	CreatedAt time.Time
}

type FileAction string

const (
	FileActionCreate FileAction = "CREATE"
	FileActionRead   FileAction = "READ"
	FileActionUpdate FileAction = "UPDATE"
	FileActionDelete FileAction = "DELETE"
)
