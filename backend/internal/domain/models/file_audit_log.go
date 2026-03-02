package models

import (
	"time"

	"github.com/google/uuid"
)

type FileAuditLog struct {
	ID        uuid.UUID
	UserID    uuid.UUID // foreign key to User.ID
	FileID    uuid.UUID // foreign key to File.ID
	Event     FileAuditEvent
	CreatedAt time.Time
}

type FileAuditEvent string

const (
	FileAuditEventUploaded   FileAuditEvent = "UPLOADED"
	FileAuditEventDownloaded FileAuditEvent = "DOWNLOADED"
	FileAuditEventDeleted    FileAuditEvent = "DELETED"
	FileAuditEventShared     FileAuditEvent = "SHARED"
	FileAuditEventRestored   FileAuditEvent = "RESTORED"
	FileAuditEventUnshared   FileAuditEvent = "UNSHARED"
)
