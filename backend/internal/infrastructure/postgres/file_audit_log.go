package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type FileAuditLogRepository struct {
	db *PostgresDB
}

// NewFileAuditLogRepository creates a new FileAuditLogRepository instance
func NewFileAuditLogRepository(db *PostgresDB) *FileAuditLogRepository {
	return &FileAuditLogRepository{db: db}
}

// CreateEvent inserts a new file audit log event into the database
func (r *FileAuditLogRepository) CreateEvent(ctx context.Context, event *models.FileAuditLog) error {
	query := `
		INSERT INTO file_audit_logs (
			id,
			user_id,
			file_id,
			action,
			created_at
		)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING created_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		event.ID,
		event.UserID,
		event.FileID,
		event.Action,
	).Scan(&event.CreatedAt)

	return err
}
