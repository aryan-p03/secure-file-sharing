package postgres

import (
	"errors"
	"secure-file-sharing/backend/internal/domain/domainerrors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// MapPostgresError maps Postgres-specific errors to domain-specific errors
func MapPostgresError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return domainerrors.ErrRecordNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			switch pgErr.ConstraintName {
			case "users_username_key":
				return domainerrors.ErrUsernameAlreadyExists
			case "users_email_key":
				return domainerrors.ErrEmailAlreadyInUse
			}
		}
	}

	return err
}
