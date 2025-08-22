package domain

import "context"

//go:generate mockgen -package=mocks -destination=../mocks/db_mock.go secure-file-sharing/backend/internal/domain DB

type DB interface {
	Ping(ctx context.Context) error
}
