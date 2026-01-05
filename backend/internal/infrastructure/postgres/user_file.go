package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"time"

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

// GetFileWithKeyForUser retrieves the file metadata along with the encrypted file key for a given user and file
func (r *userFileRepository) GetFileWithKeyForUser(ctx context.Context, userID, fileID string) (*models.File, string, time.Time, error) {
	query := `
		SELECT f.id, f.owner_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
			uf.encrypted_file_key, uf.shared_at
		FROM user_files uf
		JOIN files f ON f.id = uf.file_id
		WHERE uf.user_id = $1
			AND uf.file_id = $2
			AND f.deleted = FALSE;
	`

	var file models.File
	var encryptedFileKey string
	var sharedAt time.Time

	err := r.db.pool.QueryRow(ctx, query, userID, fileID).Scan(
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
		&encryptedFileKey,
		&sharedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", time.Time{}, domainerrors.ErrUserFileNotFound
		}
		return nil, "", time.Time{}, err
	}

	return &file, encryptedFileKey, sharedAt, nil
}
