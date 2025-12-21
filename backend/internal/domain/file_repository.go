package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -package=mocks -destination=../mocks/file_repository_mock.go secure-file-sharing/backend/internal/domain FileRepository

type FileRepository interface {
	CreateFile(ctx context.Context, file *models.File) error
}
