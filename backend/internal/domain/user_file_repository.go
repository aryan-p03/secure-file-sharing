package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=user_file_repository.go -destination=../mocks/domain/user_file_repository_mock.go -package=domainmocks

type UserFileRepository interface {
	CreateUserFile(ctx context.Context, userFile *models.UserFile) error
	CheckUserFileExists(ctx context.Context, userID, fileID string) (bool, error)
	GetUserFileByUserIDAndFileID(ctx context.Context, userID, fileID string) (*models.UserFile, error)
}
