package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID           uuid.UUID
	UserID       uuid.UUID // foreign key to User.ID
	ResourceID   uuid.UUID // foreign key to File.ID or Folder.ID
	ResourceType ResourceType
	Event        AuditEvent
	CreatedAt    time.Time
}

type ResourceType string

const (
	ResourceTypeFile   ResourceType = "FILE"
	ResourceTypeFolder ResourceType = "FOLDER"
)

type AuditEvent string

const (
	AuditEventCreated    AuditEvent = "CREATED"
	AuditEventUploaded   AuditEvent = "UPLOADED"
	AuditEventDownloaded AuditEvent = "DOWNLOADED"
	AuditEventDeleted    AuditEvent = "DELETED"
	AuditEventShared     AuditEvent = "SHARED"
	AuditEventRestored   AuditEvent = "RESTORED"
	AuditEventUnshared   AuditEvent = "UNSHARED"
	AuditEventRenamed    AuditEvent = "RENAMED"
)
