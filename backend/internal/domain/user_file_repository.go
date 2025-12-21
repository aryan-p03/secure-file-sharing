package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -package=mocks -destination=../mocks/user_file_repository_mock.go secure-file-sharing/backend/internal/domain UserFileRepository

type UserFileRepository interface {
	CreateUserFile(ctx context.Context, userFile *models.UserFile) error
}
