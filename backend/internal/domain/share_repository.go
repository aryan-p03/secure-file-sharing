package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=share_repository.go -destination=../mocks/domain/share_repository_mock.go -package=domainmocks

type ShareRepository interface {
	CreateShare(ctx context.Context, share *models.Share) error
	CheckShareExists(ctx context.Context, userID, resourceID string) (bool, error)
	GetSharedFile(ctx context.Context, userID, fileID string) (*models.SharedFile, error)
	GetSharedFolder(ctx context.Context, userID, folderID string) (*models.SharedFolder, error)
	GetSharedFiles(ctx context.Context, userID string, folderID *string, scope models.Scope, limit, offset int) ([]*models.SharedFile, int, error)
	GetSharedFolders(ctx context.Context, userID string, parentID *string, scope models.Scope, limit, offset int) ([]*models.SharedFolder, int, error)
	GetSharedUsers(ctx context.Context, resourceID string, limit, offset int) ([]*models.SharedUser, int, error)
	DeleteShare(ctx context.Context, userID, resourceID string) (bool, error)
}
