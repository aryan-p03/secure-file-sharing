package application

import (
	"context"
	"fmt"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
)

//go:generate mockgen -source=folder_service.go -destination=../mocks/application/folder_service_mock.go -package=applicationmocks

// FolderService defines the interface for folder-related operations
type FolderService interface {
	CreateFolder(ctx context.Context, userID uuid.UUID, encryptedFolderName, encryptedFolderKey string, parentID *uuid.UUID) (*models.Folder, error)
	GetFolder(ctx context.Context, userID, folderID uuid.UUID) (*models.SharedFolder, error)
	GetFolders(ctx context.Context, userID uuid.UUID, parentID *string, scope models.Scope, limit, offset int) ([]*models.SharedFolder, int, error)
	RenameFolder(ctx context.Context, userID, folderID uuid.UUID, encryptedFolderName string) error
}

type folderService struct {
	folderRepo   domain.FolderRepository
	shareRepo    domain.ShareRepository
	auditLogRepo domain.AuditLogRepository
}

// NewFolderService creates a new instance of folderService
func NewFolderService(folderRepo domain.FolderRepository, shareRepo domain.ShareRepository, auditLogRepo domain.AuditLogRepository) FolderService {
	return &folderService{folderRepo: folderRepo, shareRepo: shareRepo, auditLogRepo: auditLogRepo}
}

// CreateFolder creates a new folder owned by the user
func (s *folderService) CreateFolder(ctx context.Context, userID uuid.UUID, encryptedFolderName, encryptedFolderKey string, parentID *uuid.UUID) (*models.Folder, error) {
	if encryptedFolderName == "" {
		return nil, domainerrors.ErrEncryptedFolderNameMissing
	}
	if encryptedFolderKey == "" {
		return nil, domainerrors.ErrEncryptedFolderKeyMissing
	}

	if parentID != nil {
		if *parentID == uuid.Nil {
			return nil, domainerrors.ErrParentFolderIDInvalid
		}

		parentFolder, err := s.folderRepo.GetFolderByID(ctx, parentID.String())
		if err != nil {
			if err == domainerrors.ErrFolderNotFound {
				return nil, domainerrors.ErrParentFolderNotFound
			}
			return nil, fmt.Errorf("failed to get parent folder: %w", err)
		}

		if parentFolder.Deleted {
			return nil, domainerrors.ErrParentFolderNotFound
		}

		if parentFolder.OwnerID != userID {
			return nil, domainerrors.ErrParentFolderNotFound
		}
	}

	folder := &models.Folder{
		ID:                  uuid.New(),
		OwnerID:             userID,
		ParentID:            parentID,
		EncryptedFolderName: encryptedFolderName,
	}

	if err := s.folderRepo.CreateFolder(ctx, folder); err != nil {
		return nil, fmt.Errorf("failed to create folder: %w", err)
	}

	share := &models.Share{
		ID:           uuid.New(),
		UserID:       userID,
		FolderID:     &folder.ID,
		EncryptedKey: encryptedFolderKey,
	}

	// Folder must be shared with the owner upon creation
	if err := s.shareRepo.CreateShare(ctx, share); err != nil {
		return nil, fmt.Errorf("failed to create share record: %w", err)
	}

	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   folder.ID,
		ResourceType: models.ResourceTypeFolder,
		Event:        models.AuditEventCreated,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create audit log event: %w", err)
	}

	return folder, nil
}

// GetFolder retrieves a folder's metadata and encrypted key for a user.
func (s *folderService) GetFolder(ctx context.Context, userID, folderID uuid.UUID) (*models.SharedFolder, error) {
	sharedFolder, err := s.shareRepo.GetSharedFolder(ctx, userID.String(), folderID.String())
	if err != nil {
		if err == domainerrors.ErrFolderNotFound {
			return nil, domainerrors.ErrFolderNotFound
		}
		return nil, fmt.Errorf("failed to get shared folder: %w", err)
	}

	return sharedFolder, nil
}

// GetFolders retrieves a list of folders by parent and scope.
func (s *folderService) GetFolders(ctx context.Context, userID uuid.UUID, parentID *string, scope models.Scope, limit, offset int) ([]*models.SharedFolder, int, error) {
	sharedFolders, totalCount, err := s.shareRepo.GetSharedFolders(ctx, userID.String(), parentID, scope, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get shared folders: %w", err)
	}

	return sharedFolders, totalCount, nil
}

// RenameFolder patches only the encrypted folder name for a folder owner.
func (s *folderService) RenameFolder(ctx context.Context, userID, folderID uuid.UUID, encryptedFolderName string) error {
	if encryptedFolderName == "" {
		return domainerrors.ErrEncryptedFolderNameMissing
	}

	folder, err := s.folderRepo.GetFolderByID(ctx, folderID.String())
	if err != nil {
		if err == domainerrors.ErrFolderNotFound {
			return domainerrors.ErrFolderNotFound
		}
		return fmt.Errorf("failed to get folder: %w", err)
	}

	if folder.OwnerID != userID || folder.Deleted {
		return domainerrors.ErrFolderAccessDenied
	}

	updated, err := s.folderRepo.UpdateEncryptedFolderName(ctx, folderID.String(), encryptedFolderName)
	if err != nil {
		return fmt.Errorf("failed to update encrypted folder name: %w", err)
	}
	if !updated {
		return domainerrors.ErrFolderAccessDenied
	}

	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   folderID,
		ResourceType: models.ResourceTypeFolder,
		Event:        models.AuditEventRenamed,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit log event: %w", err)
	}

	return nil
}
