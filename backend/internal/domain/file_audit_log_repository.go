package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -package=mocks -destination=../mocks/file_audit_log_repository_mock.go secure-file-sharing/backend/internal/domain FileAuditLogRepository

type FileAuditLogRepository interface {
	CreateEvent(ctx context.Context, event *models.FileAuditLog) error
}
