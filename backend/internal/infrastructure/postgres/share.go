package postgres

import (
	"context"
	"fmt"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/jackc/pgx/v5"
)

type shareRepository struct {
	db *postgresDB
}

// NewShareRepository creates a new shareRepository instance
func NewShareRepository(db *postgresDB) *shareRepository {
	return &shareRepository{db: db}
}

// CreateShare inserts a new share record into the database
func (r *shareRepository) CreateShare(ctx context.Context, share *models.Share) error {
	query := `
		INSERT INTO shares (
			id,
			user_id,
			file_id,
			folder_id,
			encrypted_key,
			shared_at
		)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING shared_at;
	`
	err := r.db.pool.QueryRow(ctx, query,
		share.ID,
		share.UserID,
		share.FileID,
		share.FolderID,
		share.EncryptedKey,
	).Scan(&share.SharedAt)

	return err
}

// CheckShareExists checks if a share record exists for the given userID and (fileID or folderID)
func (r *shareRepository) CheckShareExists(ctx context.Context, userID, resourceID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM shares
			WHERE user_id = $1
				AND (file_id = $2 OR folder_id = $2)
		);
	`
	var exists bool
	err := r.db.pool.QueryRow(ctx, query, userID, resourceID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetSharedFile retrieves the file metadata and encrypted key for a given user and file
func (r *shareRepository) GetSharedFile(ctx context.Context, userID, fileID string) (*models.SharedFile, error) {
	query := `
		SELECT f.id, f.owner_id, f.folder_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
			s.encrypted_key, s.shared_at
		FROM shares s
		JOIN files f ON f.id = s.file_id
		WHERE s.user_id = $1
			AND s.file_id = $2
			AND f.deleted = FALSE;
	`

	var sharedFile models.SharedFile
	sharedFile.File = &models.File{}

	err := r.db.pool.QueryRow(ctx, query, userID, fileID).Scan(
		&sharedFile.File.ID,
		&sharedFile.File.OwnerID,
		&sharedFile.File.FolderID,
		&sharedFile.File.EncryptedFileName,
		&sharedFile.File.ObjectName,
		&sharedFile.File.FileHash,
		&sharedFile.File.SizeInBytes,
		&sharedFile.File.CreatedAt,
		&sharedFile.File.UpdatedAt,
		&sharedFile.File.Deleted,
		&sharedFile.File.DeletedAt,
		&sharedFile.EncryptedKey,
		&sharedFile.SharedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainerrors.ErrShareNotFound
		}
		return nil, err
	}

	return &sharedFile, nil
}

// GetSharedFolder retrieves the folder metadata and encrypted key for a given user and folder.
func (r *shareRepository) GetSharedFolder(ctx context.Context, userID, folderID string) (*models.SharedFolder, error) {
	query := `
		SELECT fo.id, fo.owner_id, fo.parent_id, fo.encrypted_folder_name, fo.created_at, fo.updated_at, fo.deleted, fo.deleted_at,
			s.encrypted_key, s.shared_at
		FROM shares s
		JOIN folders fo ON fo.id = s.folder_id
		WHERE s.user_id = $1
			AND s.folder_id = $2
			AND fo.deleted = FALSE;
	`

	var sharedFolder models.SharedFolder
	sharedFolder.Folder = &models.Folder{}

	err := r.db.pool.QueryRow(ctx, query, userID, folderID).Scan(
		&sharedFolder.Folder.ID,
		&sharedFolder.Folder.OwnerID,
		&sharedFolder.Folder.ParentID,
		&sharedFolder.Folder.EncryptedFolderName,
		&sharedFolder.Folder.CreatedAt,
		&sharedFolder.Folder.UpdatedAt,
		&sharedFolder.Folder.Deleted,
		&sharedFolder.Folder.DeletedAt,
		&sharedFolder.EncryptedKey,
		&sharedFolder.SharedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainerrors.ErrFolderNotFound
		}
		return nil, err
	}

	return &sharedFolder, nil
}

// GetSharedFiles retrieves a paginated list of files along with their encrypted keys for a given user and scope.
func (r *shareRepository) GetSharedFiles(ctx context.Context, userID string, folderID *string, scope models.Scope, limit, offset int) ([]*models.SharedFile, int, error) {
	whereClause := ""
	switch scope {
	case models.ScopeOwned:
		whereClause += "f.deleted = FALSE AND f.owner_id = $1 AND s.user_id = $1"
	case models.ScopeSharedWithMe:
		whereClause += "f.deleted = FALSE AND s.user_id = $1 AND f.owner_id != $1"
	case models.ScopeSharedWithOthers:
		whereClause += "f.deleted = FALSE AND f.owner_id = $1 AND s.user_id = $1 AND EXISTS (SELECT 1 FROM shares s2 WHERE s2.file_id = f.id AND s2.user_id <> $1)"
	case models.ScopeDeleted:
		whereClause += "f.deleted = TRUE AND f.owner_id = $1 AND s.user_id = $1"
	default:
		return nil, 0, fmt.Errorf("invalid scope: %s", scope)
	}

	var rows pgx.Rows
	var err error
	if scope == models.ScopeOwned {
		if folderID != nil {
			query := `
				SELECT f.id, f.owner_id, f.folder_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
					s.encrypted_key, s.shared_at,
					COUNT(*) OVER() AS total_count
				FROM shares s
				JOIN files f ON f.id = s.file_id
				WHERE ` + whereClause + ` AND f.folder_id = $2
				ORDER BY s.shared_at DESC
				LIMIT $3 OFFSET $4;
			`
			rows, err = r.db.pool.Query(ctx, query, userID, *folderID, limit, offset)
		} else {
			query := `
				SELECT f.id, f.owner_id, f.folder_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
					s.encrypted_key, s.shared_at,
					COUNT(*) OVER() AS total_count
				FROM shares s
				JOIN files f ON f.id = s.file_id
				WHERE ` + whereClause + ` AND f.folder_id IS NULL
				ORDER BY s.shared_at DESC
				LIMIT $2 OFFSET $3;
			`
			rows, err = r.db.pool.Query(ctx, query, userID, limit, offset)
		}
	} else {
		if folderID != nil {
			query := `
				SELECT f.id, f.owner_id, f.folder_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
					s.encrypted_key, s.shared_at,
					COUNT(*) OVER() AS total_count
				FROM shares s
				JOIN files f ON f.id = s.file_id
				WHERE ` + whereClause + ` AND f.folder_id = $2
				ORDER BY s.shared_at DESC
				LIMIT $3 OFFSET $4;
			`
			rows, err = r.db.pool.Query(ctx, query, userID, *folderID, limit, offset)
		} else {
			query := `
				SELECT f.id, f.owner_id, f.folder_id, f.encrypted_file_name, f.object_name, f.file_hash, f.size_in_bytes, f.created_at, f.updated_at, f.deleted, f.deleted_at,
					s.encrypted_key, s.shared_at,
					COUNT(*) OVER() AS total_count
				FROM shares s
				JOIN files f ON f.id = s.file_id
				WHERE ` + whereClause + `
				ORDER BY s.shared_at DESC
				LIMIT $2 OFFSET $3;
			`
			rows, err = r.db.pool.Query(ctx, query, userID, limit, offset)
		}
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var sharedFiles []*models.SharedFile
	var totalCount int

	for rows.Next() {
		var sharedFile models.SharedFile
		sharedFile.File = &models.File{}

		err := rows.Scan(
			&sharedFile.File.ID,
			&sharedFile.File.OwnerID,
			&sharedFile.File.FolderID,
			&sharedFile.File.EncryptedFileName,
			&sharedFile.File.ObjectName,
			&sharedFile.File.FileHash,
			&sharedFile.File.SizeInBytes,
			&sharedFile.File.CreatedAt,
			&sharedFile.File.UpdatedAt,
			&sharedFile.File.Deleted,
			&sharedFile.File.DeletedAt,
			&sharedFile.EncryptedKey,
			&sharedFile.SharedAt,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}

		sharedFiles = append(sharedFiles, &sharedFile)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return sharedFiles, totalCount, nil
}

// GetSharedFolders retrieves a paginated list of folders along with their encrypted keys for a given user and scope.
func (r *shareRepository) GetSharedFolders(ctx context.Context, userID string, parentID *string, scope models.Scope, limit, offset int) ([]*models.SharedFolder, int, error) {
	whereClause := ""
	switch scope {
	case models.ScopeOwned:
		whereClause += "fo.deleted = FALSE AND fo.owner_id = $1 AND s.user_id = $1"
	case models.ScopeDeleted:
		whereClause += "fo.deleted = TRUE AND fo.owner_id = $1 AND s.user_id = $1"
	default:
		return nil, 0, fmt.Errorf("invalid scope: %s", scope)
	}

	var parentIDValue interface{}
	if parentID != nil {
		parentIDValue = *parentID
	}

	query := `
		SELECT fo.id, fo.owner_id, fo.parent_id, fo.encrypted_folder_name, fo.created_at, fo.updated_at, fo.deleted, fo.deleted_at,
			s.encrypted_key, s.shared_at,
			COUNT(*) OVER() AS total_count
		FROM shares s
		JOIN folders fo ON fo.id = s.folder_id
		WHERE ` + whereClause + `
			AND ((fo.parent_id = $2) OR ($2 IS NULL AND fo.parent_id IS NULL))
		ORDER BY s.shared_at DESC
		LIMIT $3 OFFSET $4;
	`

	rows, err := r.db.pool.Query(ctx, query, userID, parentIDValue, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var sharedFolders []*models.SharedFolder
	var totalCount int

	for rows.Next() {
		var sharedFolder models.SharedFolder
		sharedFolder.Folder = &models.Folder{}

		err := rows.Scan(
			&sharedFolder.Folder.ID,
			&sharedFolder.Folder.OwnerID,
			&sharedFolder.Folder.ParentID,
			&sharedFolder.Folder.EncryptedFolderName,
			&sharedFolder.Folder.CreatedAt,
			&sharedFolder.Folder.UpdatedAt,
			&sharedFolder.Folder.Deleted,
			&sharedFolder.Folder.DeletedAt,
			&sharedFolder.EncryptedKey,
			&sharedFolder.SharedAt,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}

		sharedFolders = append(sharedFolders, &sharedFolder)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return sharedFolders, totalCount, nil
}

// GetSharedUsers retrieves a paginated list of users with whom a resource is shared, excluding the owner.
func (r *shareRepository) GetSharedUsers(ctx context.Context, resourceID string, limit, offset int) ([]*models.SharedUser, int, error) {
	query := `
		SELECT u.id, u.username, u.email, s.shared_at,
			COUNT(*) OVER() AS total_count
		FROM shares s
		JOIN users u ON u.id = s.user_id
		LEFT JOIN files f ON f.id = s.file_id
		LEFT JOIN folders fo ON fo.id = s.folder_id
		WHERE
			(s.file_id = $1 AND f.deleted = FALSE AND u.id != f.owner_id)
		OR (s.folder_id = $1 AND fo.deleted = FALSE AND u.id != fo.owner_id)
		ORDER BY s.shared_at DESC
		LIMIT $2 OFFSET $3;
	`

	rows, err := r.db.pool.Query(ctx, query, resourceID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var shares []*models.SharedUser
	var totalCount int
	for rows.Next() {
		var sharedUser models.SharedUser
		var count int
		err := rows.Scan(&sharedUser.UserID, &sharedUser.Username, &sharedUser.Email, &sharedUser.SharedAt, &count)
		if err != nil {
			return nil, 0, err
		}
		shares = append(shares, &sharedUser)
		totalCount = count
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return shares, totalCount, nil
}

// DeleteShare deletes a share record for the given userID and resourceID.
// Returns true if a record was deleted, false if no record was found to delete.
func (r *shareRepository) DeleteShare(ctx context.Context, userID, resourceID string) (bool, error) {
	query := `
		DELETE FROM shares
		WHERE user_id = $1 AND (file_id = $2 OR folder_id = $2);
	`

	cmdTag, err := r.db.pool.Exec(ctx, query, userID, resourceID)
	if err != nil {
		return false, err
	}

	return cmdTag.RowsAffected() > 0, nil
}
