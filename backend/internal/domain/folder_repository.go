package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=folder_repository.go -destination=../mocks/domain/folder_repository_mock.go -package=domainmocks

type FolderRepository interface {
	CreateFolder(ctx context.Context, folder *models.Folder) error
	GetFolderByID(ctx context.Context, folderID string) (*models.Folder, error)
	UpdateEncryptedFolderName(ctx context.Context, folderID, encryptedFolderName string) (bool, error)
}
