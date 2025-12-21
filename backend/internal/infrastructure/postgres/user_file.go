package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type UserFileRepository struct {
	db *PostgresDB
}

// NewUserFileRepository creates a new UserFileRepository instance
func NewUserFileRepository(db *PostgresDB) *UserFileRepository {
	return &UserFileRepository{db: db}
}

// CreateUserFile inserts a new user_file record into the database
func (r *UserFileRepository) CreateUserFile(ctx context.Context, userFile *models.UserFile) error {
	query := `
		INSERT INTO user_files (
			user_id,
			file_id,
			encrypted_file_key,
			shared_at
		)
		VALUES ($1, $2, $3, NOW())
		RETURNING shared_at;
	`
	err := r.db.pool.QueryRow(ctx, query,
		userFile.UserID,
		userFile.FileID,
		userFile.EncryptedFileKey,
	).Scan(&userFile.SharedAt)

	return err
}
