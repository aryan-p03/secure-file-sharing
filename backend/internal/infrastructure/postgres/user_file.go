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

// GetFilesWithKeysForUser retrieves a paginated list of files along with their encrypted file keys for a given user and scope.
func (r *userFileRepository) GetFilesWithKeysForUser(ctx context.Context, userID string, scope models.FileScope, limit, offset int) ([]*models.File, []string, []time.Time, int, error) {
	whereClause := ""
	switch scope {
	case models.FileScopeOwned:
		whereClause += "f.deleted = FALSE AND f.owner_id = $1 AND uf.user_id = $1"
	case models.FileScopeSharedWithMe:
		whereClause += "f.deleted = FALSE AND uf.user_id = $1 AND f.owner_id != $1"
	case models.FileScopeSharedWithOthers:
		whereClause += "f.deleted = FALSE AND f.owner_id = $1 AND uf.user_id = $1 AND EXISTS (SELECT 1 FROM user_files uf2 WHERE uf2.file_id = f.id AND uf2.user_id <> $1)"
	case models.FileScopeDeleted:
		whereClause += "f.deleted = TRUE AND f.owner_id = $1"
	default:
		return nil, nil, nil, 0, domainerrors.ErrInvalidScopeParam
	}

	query := `
		SELECT f.id, f.owner_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
			uf.encrypted_file_key, uf.shared_at,
			COUNT(*) OVER() AS total_count
		FROM user_files uf
		JOIN files f ON f.id = uf.file_id
		WHERE ` + whereClause + `
		ORDER BY uf.shared_at DESC
		LIMIT $2 OFFSET $3;
	`

	rows, err := r.db.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	defer rows.Close()

	var files []*models.File
	var encryptedFileKeys []string
	var sharedAts []time.Time
	var totalCount int

	for rows.Next() {
		var file models.File
		var encryptedFileKey string
		var sharedAt time.Time
		var count int

		err := rows.Scan(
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
			&count,
		)
		if err != nil {
			return nil, nil, nil, 0, err
		}

		files = append(files, &file)
		encryptedFileKeys = append(encryptedFileKeys, encryptedFileKey)
		sharedAts = append(sharedAts, sharedAt)
		totalCount = count
	}

	if err = rows.Err(); err != nil {
		return nil, nil, nil, 0, err
	}

	return files, encryptedFileKeys, sharedAts, totalCount, nil
}

// GetSharesForFile retrieves a paginated list of users with whom a file is shared, excluding the owner.
func (r *userFileRepository) GetSharesForFile(ctx context.Context, fileID string, limit, offset int) ([]*models.FileShare, int, error) {
	query := `
		SELECT u.id, u.username, u.email, uf.shared_at,
			COUNT(*) OVER() AS total_count
		FROM user_files uf
		JOIN users u ON u.id = uf.user_id
		JOIN files f ON f.id = uf.file_id
		WHERE uf.file_id = $1
			AND f.deleted = FALSE
			AND u.id != f.owner_id
		ORDER BY uf.shared_at DESC
		LIMIT $2 OFFSET $3;
	`

	rows, err := r.db.pool.Query(ctx, query, fileID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var shares []*models.FileShare
	var totalCount int
	for rows.Next() {
		var share models.FileShare
		var count int
		err := rows.Scan(&share.UserID, &share.Username, &share.Email, &share.SharedAt, &count)
		if err != nil {
			return nil, 0, err
		}
		shares = append(shares, &share)
		totalCount = count
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return shares, totalCount, nil
}

// DeleteUserFile deletes a user_file record for the given userID and fileID.
// Returns true if a record was deleted, false if no record was found to delete.
func (r *userFileRepository) DeleteUserFile(ctx context.Context, userID, fileID string) (bool, error) {
	query := `
		DELETE FROM user_files
		WHERE user_id = $1 AND file_id = $2
		`

	cmdTag, err := r.db.pool.Exec(ctx, query, userID, fileID)
	if err != nil {
		return false, err
	}

	return cmdTag.RowsAffected() > 0, nil
}
