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
			folder_id,
			encrypted_file_name,
			object_name,
			file_hash,
			size_in_bytes,
			created_at,
			updated_at,
			deleted
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW(), FALSE)
		RETURNING created_at, updated_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		file.ID,
		file.OwnerID,
		file.FolderID,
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

// CheckUserOwnsFile checks if a user is the owner of a specific file
func (r *fileRepository) CheckUserOwnsFile(ctx context.Context, userID, fileID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM files
			WHERE id = $1 AND owner_id = $2
		);
	`

	var exists bool
	err := r.db.pool.QueryRow(ctx, query, fileID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// UpdateEncryptedFileName updates the encrypted file name for a non-deleted file.
func (r *fileRepository) UpdateEncryptedFileName(ctx context.Context, fileID, encryptedFileName string) (bool, error) {
	query := `
		UPDATE files
		SET encrypted_file_name = $2, updated_at = NOW()
		WHERE id = $1
		AND deleted = FALSE;
	`

	result, err := r.db.pool.Exec(ctx, query, fileID, encryptedFileName)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}

// DeleteFile marks a file as deleted in the database.
// This only marks the file as deleted, it does not remove the file from storage.
// If the file is already marked as deleted, it returns false without error.
func (r *fileRepository) DeleteFile(ctx context.Context, fileID string) (bool, error) {
	query := `
		UPDATE files
		SET deleted = TRUE, updated_at = NOW(), deleted_at = NOW()
		WHERE id = $1
		AND deleted = FALSE;
	`

	result, err := r.db.pool.Exec(ctx, query, fileID)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}

// RestoreFile unmarks a file as deleted in the database.
// This only unmarks the file as deleted, it does not restore the file in storage.
// If the file is not marked as deleted, it returns false without error.
func (r *fileRepository) RestoreFile(ctx context.Context, fileID string) (bool, error) {
	query := `
		UPDATE files
		SET deleted = FALSE, updated_at = NOW(), deleted_at = NULL
		WHERE id = $1
		AND deleted = TRUE;
	`

	result, err := r.db.pool.Exec(ctx, query, fileID)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}
