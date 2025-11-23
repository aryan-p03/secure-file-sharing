package postgres

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

type UserRepository struct {
	db *PostgresDB
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(db *PostgresDB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user into the database
func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (
			id,
			username,
			email,
			password_hash,
			created_at,
			public_key,
			encrypted_private_key
		)
		VALUES ($1, $2, $3, $4, NOW(), $5, $6)
		RETURNING created_at;
	`

	err := r.db.pool.QueryRow(ctx, query,
		user.ID,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.PublicKey,
		user.EncryptedPrivateKey,
	).Scan(&user.CreatedAt)

	return MapPostgresError(err)
}
