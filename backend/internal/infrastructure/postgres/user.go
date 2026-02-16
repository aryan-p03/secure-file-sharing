package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"

	"github.com/jackc/pgx/v5"
)

type userRepository struct {
	db *postgresDB
}

// NewUserRepository creates a new userRepository instance
func NewUserRepository(db *postgresDB) *userRepository {
	return &userRepository{db: db}
}

// CheckUserIDExists checks if a user ID exists in the database
func (r *userRepository) CheckUserIDExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1);`
	err := r.db.pool.QueryRow(ctx, query, userID).Scan(&exists)
	return exists, err
}

// CheckUsernameExists checks if a username already exists in the database
func (r *userRepository) CheckUsernameExists(ctx context.Context, username string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username=$1);`
	err := r.db.pool.QueryRow(ctx, query, username).Scan(&exists)
	return exists, err
}

// CheckEmailExists checks if an email already exists in the database
func (r *userRepository) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1);`
	err := r.db.pool.QueryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

// CreateUser inserts a new user into the database
func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (
			id,
			username,
			email,
			password_hash,
			created_at,
			public_key,
			encrypted_private_key,
			private_key_salt,
			private_key_iv
		)
		VALUES ($1, $2, $3, $4, NOW(), $5, $6, $7, $8)
		RETURNING created_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		user.ID,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.PublicKey,
		user.EncryptedPrivateKey,
		user.PrivateKeySalt,
		user.PrivateKeyIV,
	).Scan(&user.CreatedAt)

	return err
}

// GetUserByUsername retrieves a user by their username
func (r *userRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT
			id,
			username,
			email,
			password_hash,
			created_at,
			public_key,
			encrypted_private_key,
			private_key_salt,
			private_key_iv
		FROM users
		WHERE username = $1;
	`

	user := &models.User{}
	err := r.db.pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.PublicKey,
		&user.EncryptedPrivateKey,
		&user.PrivateKeySalt,
		&user.PrivateKeyIV,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainerrors.ErrUsernameNotFound
		}
		return nil, err
	}

	return user, nil
}

// SearchUsers retrieves a list of users where the username or email matches the search term.
// It excludes the user with the specified ID.
func (r *userRepository) SearchUsers(ctx context.Context, id, search string, limit, offset int) ([]*dto.UserSearchResponse, int, error) {
	query := `
		SELECT
			id,
			username,
			email,
			COUNT(*) OVER() AS total_count
		FROM users
		WHERE id != $1
			AND (
				username ILIKE '%' || $2 || '%'
				OR email ILIKE '%' || $2 || '%'
			)
		ORDER BY username
		LIMIT $3 OFFSET $4;
	`

	rows, err := r.db.pool.Query(ctx, query, id, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []*dto.UserSearchResponse{}
	var totalCount int
	for rows.Next() {
		user := &dto.UserSearchResponse{}
		err := rows.Scan(
			&user.UserID,
			&user.Username,
			&user.Email,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, totalCount, nil
}

func (r *userRepository) GetUserPublicKey(ctx context.Context, userID string) (*dto.UserPublicKeyResponse, error) {
	query := `
		SELECT
			id,
			public_key
		FROM users
		WHERE id = $1;
	`

	userPublicKey := &dto.UserPublicKeyResponse{}
	err := r.db.pool.QueryRow(ctx, query, userID).Scan(
		&userPublicKey.UserID,
		&userPublicKey.PublicKey,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainerrors.ErrUserIDNotFound
		}
		return nil, err
	}

	return userPublicKey, nil
}
