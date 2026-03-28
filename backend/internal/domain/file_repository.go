package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=file_repository.go -destination=../mocks/domain/file_repository_mock.go -package=domainmocks

type FileRepository interface {
	CreateFile(ctx context.Context, file *models.File) error
	GetEncryptedFileNameAndSizeByID(ctx context.Context, fileID string) (string, int64, error)
	CheckUserOwnsFile(ctx context.Context, userID, fileID string) (bool, error)
	UpdateEncryptedFileName(ctx context.Context, fileID, encryptedFileName string) (bool, error)
	DeleteFile(ctx context.Context, fileID string) (bool, error)
	RestoreFile(ctx context.Context, fileID string) (bool, error)
}
