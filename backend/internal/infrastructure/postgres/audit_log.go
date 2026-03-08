package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type auditLogRepository struct {
	db *postgresDB
}

// NewAuditLogRepository creates a new auditLogRepository instance
func NewAuditLogRepository(db *postgresDB) *auditLogRepository {
	return &auditLogRepository{db: db}
}

// CreateEvent inserts a new audit log record into the database
func (r *auditLogRepository) CreateEvent(ctx context.Context, event *models.AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id,
			user_id,
			resource_id,
			resource_type,
			event,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING created_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		event.ID,
		event.UserID,
		event.ResourceID,
		event.ResourceType,
		event.Event,
	).Scan(&event.CreatedAt)

	return err
}
