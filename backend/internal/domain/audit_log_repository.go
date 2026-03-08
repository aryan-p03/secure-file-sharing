package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=audit_log_repository.go -destination=../mocks/domain/audit_log_repository_mock.go -package=domainmocks

type AuditLogRepository interface {
	CreateEvent(ctx context.Context, event *models.AuditLog) error
}
