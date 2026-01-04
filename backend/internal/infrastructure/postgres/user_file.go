package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/jackc/pgx/v5"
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

// CheckUserFileExists checks if a user_file record exists for the given userID and fileID
func (r *userFileRepository) CheckUserFileExists(ctx context.Context, userID, fileID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_files
			WHERE user_id = $1 AND file_id = $2
		);
	`
	var exists bool
	err := r.db.pool.QueryRow(ctx, query, userID, fileID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetUserFileByUserIDAndFileID retrieves a user_file record by userID and fileID
func (r *userFileRepository) GetUserFileByUserIDAndFileID(ctx context.Context, userID, fileID string) (*models.UserFile, error) {
	query := `
		SELECT user_id, file_id, encrypted_file_key, shared_at
		FROM user_files
		WHERE user_id = $1 AND file_id = $2;
	`

	var userFile models.UserFile
	err := r.db.pool.QueryRow(ctx, query, userID, fileID).Scan(
		&userFile.UserID,
		&userFile.FileID,
		&userFile.EncryptedFileKey,
		&userFile.SharedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &userFile, nil
}
