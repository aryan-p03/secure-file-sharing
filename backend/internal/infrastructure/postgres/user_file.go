package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type userFileRepository struct {
	db *postgresDB
}

// NewUserFileRepository creates a new userFileRepository instance
func NewUserFileRepository(db *postgresDB) *userFileRepository {
	return &userFileRepository{db: db}
}

// CreateUserFile inserts a new user_file record into the database
func (r *userFileRepository) CreateUserFile(ctx context.Context, userFile *models.UserFile) error {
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
