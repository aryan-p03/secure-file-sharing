package domain

import "context"

//go:generate mockgen -source=db.go -destination=../mocks/domain/db_mock.go -package=domainmocks

type DB interface {
	Ping(ctx context.Context) error
}
