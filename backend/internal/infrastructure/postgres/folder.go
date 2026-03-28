package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/jackc/pgx/v5"
)

type folderRepository struct {
	db *postgresDB
}

// NewFolderRepository creates a new folderRepository instance
func NewFolderRepository(db *postgresDB) *folderRepository {
	return &folderRepository{db: db}
}

// CreateFolder inserts a new folder record into the database
func (r *folderRepository) CreateFolder(ctx context.Context, folder *models.Folder) error {
	query := `
		INSERT INTO folders (
			id,
			owner_id,
			parent_id,
			encrypted_folder_name,
			created_at,
			updated_at,
			deleted
		)
		VALUES ($1, $2, $3, $4, NOW(), NOW(), FALSE)
		RETURNING created_at, updated_at;
	`

	return r.db.pool.QueryRow(ctx, query,
		folder.ID,
		folder.OwnerID,
		folder.ParentID,
		folder.EncryptedFolderName,
	).Scan(&folder.CreatedAt, &folder.UpdatedAt)
}

// GetFolderByID retrieves a folder by its ID
func (r *folderRepository) GetFolderByID(ctx context.Context, folderID string) (*models.Folder, error) {
	query := `
		SELECT
			id,
			owner_id,
			parent_id,
			encrypted_folder_name,
			created_at,
			updated_at,
			deleted,
			deleted_at
		FROM folders
		WHERE id = $1;
	`

	folder := &models.Folder{}
	err := r.db.pool.QueryRow(ctx, query, folderID).Scan(
		&folder.ID,
		&folder.OwnerID,
		&folder.ParentID,
		&folder.EncryptedFolderName,
		&folder.CreatedAt,
		&folder.UpdatedAt,
		&folder.Deleted,
		&folder.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainerrors.ErrFolderNotFound
		}
		return nil, err
	}

	return folder, nil
}

// UpdateEncryptedFolderName updates the encrypted folder name for a non-deleted folder.
func (r *folderRepository) UpdateEncryptedFolderName(ctx context.Context, folderID, encryptedFolderName string) (bool, error) {
	query := `
		UPDATE folders
		SET encrypted_folder_name = $2, updated_at = NOW()
		WHERE id = $1
		AND deleted = FALSE;
	`

	result, err := r.db.pool.Exec(ctx, query, folderID, encryptedFolderName)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}
