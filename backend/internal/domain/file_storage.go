package domain

import (
	"context"
)

//go:generate mockgen -package=mocks -destination=../mocks/file_storage_mock.go secure-file-sharing/backend/internal/domain FileStorage

type FileStorage interface {
	HealthCheck(ctx context.Context) error
	EnsureBucketExists(ctx context.Context, bucketName string) error
}
