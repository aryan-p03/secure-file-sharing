package domain

import (
	"context"
	"io"
)

//go:generate mockgen -source=file_storage.go -destination=../mocks/domain/file_storage_mock.go -package=domainmocks

type FileStorage interface {
	HealthCheck(ctx context.Context) error
	EnsureBucketExists(ctx context.Context, bucketName string) error

	UploadFile(ctx context.Context, bucketName, objectName string, reader io.Reader, fileSize int64) error
	DownloadFile(ctx context.Context, bucketName, objectName string) (io.ReadCloser, error)
}
