package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=file_audit_log_repository.go -destination=../mocks/domain/file_audit_log_repository_mock.go -package=domainmocks

type FileAuditLogRepository interface {
	CreateEvent(ctx context.Context, event *models.FileAuditLog) error
}
