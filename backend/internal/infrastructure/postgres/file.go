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

// GetEncryptedFileNameAndSizeByID retrieves the encrypted file name and size for a given file ID
func (r *fileRepository) GetEncryptedFileNameAndSizeByID(ctx context.Context, fileID string) (string, int64, error) {
	query := `
		SELECT encrypted_file_name, size_in_bytes
		FROM files
		WHERE id = $1;
	`

	var encryptedFileName string
	var sizeInBytes int64

	err := r.db.pool.QueryRow(ctx, query, fileID).Scan(&encryptedFileName, &sizeInBytes)
	if err != nil {
		return "", 0, err
	}

	return encryptedFileName, sizeInBytes, nil
}

// GetFileByID retrieves a file record by its ID
func (r *fileRepository) GetFileByID(ctx context.Context, fileID string) (*models.File, error) {
	query := `
		SELECT id, owner_id, encrypted_file_name, object_name, file_hash, size_in_bytes, created_at, updated_at, deleted, deleted_at
		FROM files
		WHERE id = $1;
	`

	file := &models.File{}
	err := r.db.pool.QueryRow(ctx, query, fileID).Scan(
		&file.ID,
		&file.OwnerID,
		&file.EncryptedFileName,
		&file.ObjectName,
		&file.FileHash,
		&file.SizeInBytes,
		&file.CreatedAt,
		&file.UpdatedAt,
		&file.Deleted,
		&file.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	return file, nil
}
