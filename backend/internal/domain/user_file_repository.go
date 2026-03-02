package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
	"time"
)

//go:generate mockgen -source=user_file_repository.go -destination=../mocks/domain/user_file_repository_mock.go -package=domainmocks

type UserFileRepository interface {
	CreateUserFile(ctx context.Context, userFile *models.UserFile) error
	CheckUserFileExists(ctx context.Context, userID, fileID string) (bool, error)
	GetFileWithKeyForUser(ctx context.Context, userID, fileID string) (*models.File, string, time.Time, error)
	GetFilesWithKeysForUser(ctx context.Context, userID string, scope models.FileScope, limit, offset int) ([]*models.File, []string, []time.Time, int, error)
	GetSharesForFile(ctx context.Context, fileID string, limit, offset int) ([]*models.FileShare, int, error)
	DeleteUserFile(ctx context.Context, userID, fileID string) (bool, error)
}
