package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type fileRepository struct {
	db *postgresDB
}

// NewFileRepository creates a new fileRepository instance
func NewFileRepository(db *postgresDB) *fileRepository {
	return &fileRepository{db: db}
}

// CreateFile inserts a new file record into the database
func (r *fileRepository) CreateFile(ctx context.Context, file *models.File) error {
	query := `
		INSERT INTO files (
			id,
			owner_id,
			encrypted_file_name,
			object_name,
			file_hash,
			size_in_bytes,
			created_at,
			updated_at,
			deleted
		)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW(), FALSE)
		RETURNING created_at, updated_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		file.ID,
		file.OwnerID,
		file.EncryptedFileName,
		file.ObjectName,
		file.FileHash,
		file.SizeInBytes,
	).Scan(&file.CreatedAt, &file.UpdatedAt)

	return err
}
