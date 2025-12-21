package domain

import (
	"context"
	"io"
)

//go:generate mockgen -package=mocks -destination=../mocks/file_storage_mock.go secure-file-sharing/backend/internal/domain FileStorage

type FileStorage interface {
	HealthCheck(ctx context.Context) error
	EnsureBucketExists(ctx context.Context, bucketName string) error

	UploadFile(ctx context.Context, bucketName, objectName string, reader io.Reader, fileSize int64) error
}
