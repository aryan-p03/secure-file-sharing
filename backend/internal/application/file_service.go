package application

import (
	"context"
	"fmt"
	"io"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
)

//go:generate mockgen -source=file_service.go -destination=../mocks/application/file_service_mock.go -package=applicationmocks

// FileService defines the interface for file-related operations
type FileService interface {
	UploadFile(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, encryptedFileName, encryptedFileKey, fileHash string, fileSize int64, reader io.Reader) error
	DownloadFile(ctx context.Context, userID, fileID uuid.UUID) (string, int64, io.ReadCloser, error)
	GetFile(ctx context.Context, userID, fileID uuid.UUID) (*models.SharedFile, error)
	GetFiles(ctx context.Context, userID uuid.UUID, folderID *string, scope models.Scope, limit, offset int) ([]*models.SharedFile, int, error)
	GetFileShares(ctx context.Context, userID, fileID uuid.UUID, limit, offset int) ([]*models.SharedUser, int, error)
	ShareFile(ctx context.Context, userID, fileID, recipientUserID uuid.UUID, encryptedFileKey string) error
	UnshareFile(ctx context.Context, ownerID, fileID, recipientUserID uuid.UUID) error
	RenameFile(ctx context.Context, userID, fileID uuid.UUID, encryptedFileName string) error
	DeleteFile(ctx context.Context, userID, fileID uuid.UUID) error
	RestoreFile(ctx context.Context, userID, fileID uuid.UUID) error
}

// fileService provides file related operations
type fileService struct {
	fileRepo        domain.FileRepository
	folderRepo      domain.FolderRepository
	userRepo        domain.UserRepository
	shareRepo       domain.ShareRepository
	auditLogRepo    domain.AuditLogRepository
	fileStorage     domain.FileStorage
	filesBucketName string
}

// NewFileService creates a new instance of fileService
func NewFileService(fileRepo domain.FileRepository, folderRepo domain.FolderRepository, userRepo domain.UserRepository, shareRepo domain.ShareRepository, auditLogRepo domain.AuditLogRepository, fileStorage domain.FileStorage, filesBucketName string) FileService {
	return &fileService{
		fileRepo:        fileRepo,
		folderRepo:      folderRepo,
		userRepo:        userRepo,
		shareRepo:       shareRepo,
		auditLogRepo:    auditLogRepo,
		fileStorage:     fileStorage,
		filesBucketName: filesBucketName,
	}
}

// UploadFile handles the uploading of a file and storing its metadata
func (s *fileService) UploadFile(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, encryptedFileName, encryptedFileKey, fileHash string, fileSize int64, reader io.Reader) error {
	if folderID != nil {
		if *folderID == uuid.Nil {
			return domainerrors.ErrFolderIDInvalid
		}

		folder, err := s.folderRepo.GetFolderByID(ctx, folderID.String())
		if err != nil {
			if err == domainerrors.ErrFolderNotFound {
				return domainerrors.ErrFolderNotFound
			}
			return fmt.Errorf("failed to get folder: %w", err)
		}

		if folder.Deleted || folder.OwnerID != userID {
			return domainerrors.ErrFolderNotFound
		}
	}

	fileID := uuid.New()
	objectName := fileID.String()

	err := s.fileStorage.UploadFile(ctx, s.filesBucketName, objectName, reader, fileSize)
	if err != nil {
		return fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// Created_At and Updated_At are set when inserting into the database
	file := &models.File{
		ID:                fileID,
		OwnerID:           userID,
		FolderID:          folderID,
		EncryptedFileName: encryptedFileName,
		ObjectName:        objectName,
		FileHash:          fileHash,
		SizeInBytes:       fileSize,
	}

	if err := s.fileRepo.CreateFile(ctx, file); err != nil {
		return fmt.Errorf("failed to create file record: %w", err)
	}

	// Shared_At is set when inserting into the database
	share := &models.Share{
		ID:           uuid.New(),
		UserID:       userID,
		FileID:       &fileID,
		EncryptedKey: encryptedFileKey,
	}

	// File must be shared with the owner upon upload
	if err := s.shareRepo.CreateShare(ctx, share); err != nil {
		return fmt.Errorf("failed to create share record: %w", err)
	}

	// Created_At is set when inserting into the database
	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   fileID,
		ResourceType: models.ResourceTypeFile,
		Event:        models.AuditEventUploaded,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit log event: %w", err)
	}

	return nil
}

// DownloadFile handles the downloading of a file
func (s *fileService) DownloadFile(ctx context.Context, userID, fileID uuid.UUID) (string, int64, io.ReadCloser, error) {
	userAccess, err := s.shareRepo.CheckShareExists(ctx, userID.String(), fileID.String())
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to check share exists: %w", err)
	}
	if !userAccess {
		return "", 0, nil, domainerrors.ErrFileAccessDenied
	}

	encryptedFileName, sizeInBytes, err := s.fileRepo.GetEncryptedFileNameAndSizeByID(ctx, fileID.String())
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to get file metadata: %w", err)
	}

	fileReader, err := s.fileStorage.DownloadFile(ctx, s.filesBucketName, fileID.String())
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to download file from storage: %w", err)
	}

	// Created_At is set when inserting into the database
	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   fileID,
		ResourceType: models.ResourceTypeFile,
		Event:        models.AuditEventDownloaded,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return "", 0, nil, fmt.Errorf("failed to create audit log event: %w", err)
	}

	return encryptedFileName, sizeInBytes, fileReader, nil
}

// GetFile retrieves a file's metadata and the encrypted file key for a user
func (s *fileService) GetFile(ctx context.Context, userID, fileID uuid.UUID) (*models.SharedFile, error) {
	sharedFile, err := s.shareRepo.GetSharedFile(ctx, userID.String(), fileID.String())
	if err != nil {
		if err == domainerrors.ErrShareNotFound {
			return nil, domainerrors.ErrFileAccessDenied
		}
		return nil, fmt.Errorf("failed to get shared file: %w", err)
	}

	return sharedFile, nil
}

// GetFiles retrieves a list of files' metadata and their encrypted file keys for a user.
// The scope parameter determines whether to retrieve owned, shared, or deleted files.
func (s *fileService) GetFiles(ctx context.Context, userID uuid.UUID, folderID *string, scope models.Scope, limit, offset int) ([]*models.SharedFile, int, error) {
	sharedFiles, totalCount, err := s.shareRepo.GetSharedFiles(ctx, userID.String(), folderID, scope, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get shared files: %w", err)
	}

	return sharedFiles, totalCount, nil
}

// GetFileShares retrieves a list of users with whom a file is shared with, excluding the owner.
func (s *fileService) GetFileShares(ctx context.Context, userID, fileID uuid.UUID, limit, offset int) ([]*models.SharedUser, int, error) {
	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return nil, 0, fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return nil, 0, domainerrors.ErrFileAccessDenied
	}

	sharedUsers, totalCount, err := s.shareRepo.GetSharedUsers(ctx, fileID.String(), limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get shared users: %w", err)
	}

	return sharedUsers, totalCount, nil
}

// ShareFile shares a file with another user
func (s *fileService) ShareFile(ctx context.Context, userID, fileID, recipientUserID uuid.UUID, encryptedFileKey string) error {
	if userID == recipientUserID {
		return domainerrors.ErrCannotShareFileWithSelf
	}

	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return domainerrors.ErrFileAccessDenied
	}

	recipientExists, err := s.userRepo.CheckUserIDExists(ctx, recipientUserID.String())
	if err != nil {
		return fmt.Errorf("failed to check recipient user existence: %w", err)
	}
	if !recipientExists {
		return domainerrors.ErrRecipientNotFound
	}

	alreadyShared, err := s.shareRepo.CheckShareExists(ctx, recipientUserID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check if file is already shared: %w", err)
	}
	if alreadyShared {
		return domainerrors.ErrFileAlreadySharedWithUser
	}

	// Shared_At is set when inserting into the database
	share := &models.Share{
		ID:           uuid.New(),
		UserID:       recipientUserID,
		FileID:       &fileID,
		EncryptedKey: encryptedFileKey,
	}

	if err := s.shareRepo.CreateShare(ctx, share); err != nil {
		return fmt.Errorf("failed to create share record: %w", err)
	}

	// Created_At is set when inserting into the database
	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   fileID,
		ResourceType: models.ResourceTypeFile,
		Event:        models.AuditEventShared,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit log event: %w", err)
	}

	return nil
}

// UnshareFile removes access to a file for a specific user.
func (s *fileService) UnshareFile(ctx context.Context, ownerID, fileID, recipientUserID uuid.UUID) error {
	if ownerID == recipientUserID {
		return domainerrors.ErrCannotUnshareFileWithSelf
	}

	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, ownerID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return domainerrors.ErrFileAccessDenied
	}

	deleted, err := s.shareRepo.DeleteShare(ctx, recipientUserID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to delete share record: %w", err)
	}
	if !deleted {
		return domainerrors.ErrFileNotSharedWithUser
	}

	// Created_At is set when inserting into the database
	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       ownerID,
		ResourceID:   fileID,
		ResourceType: models.ResourceTypeFile,
		Event:        models.AuditEventUnshared,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit log event: %w", err)
	}

	return nil
}

// RenameFile patches only the encrypted file name for a file owner.
func (s *fileService) RenameFile(ctx context.Context, userID, fileID uuid.UUID, encryptedFileName string) error {
	if encryptedFileName == "" {
		return domainerrors.ErrEncryptedFileNameMissing
	}

	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return domainerrors.ErrFileAccessDenied
	}

	updated, err := s.fileRepo.UpdateEncryptedFileName(ctx, fileID.String(), encryptedFileName)
	if err != nil {
		return fmt.Errorf("failed to update encrypted file name: %w", err)
	}
	if !updated {
		return domainerrors.ErrFileAccessDenied
	}

	event := &models.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		ResourceID:   fileID,
		ResourceType: models.ResourceTypeFile,
		Event:        models.AuditEventRenamed,
	}

	if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit log event: %w", err)
	}

	return nil
}

// DeleteFile marks a file as deleted
func (s *fileService) DeleteFile(ctx context.Context, userID, fileID uuid.UUID) error {
	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return domainerrors.ErrFileAccessDenied
	}

	deleted, err := s.fileRepo.DeleteFile(ctx, fileID.String())
	if err != nil {
		return fmt.Errorf("failed to mark file as deleted: %w", err)
	}

	if deleted {
		// Created_At is set when inserting into the database
		event := &models.AuditLog{
			ID:           uuid.New(),
			UserID:       userID,
			ResourceID:   fileID,
			ResourceType: models.ResourceTypeFile,
			Event:        models.AuditEventDeleted,
		}

		if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to create audit log event: %w", err)
		}
	}

	return nil
}

// RestoreFile restores a file that was marked as deleted
func (s *fileService) RestoreFile(ctx context.Context, userID, fileID uuid.UUID) error {
	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return domainerrors.ErrFileAccessDenied
	}

	restored, err := s.fileRepo.RestoreFile(ctx, fileID.String())
	if err != nil {
		return fmt.Errorf("failed to restore file: %w", err)
	}

	if restored {
		// Created_At is set when inserting into the database
		event := &models.AuditLog{
			ID:           uuid.New(),
			UserID:       userID,
			ResourceID:   fileID,
			ResourceType: models.ResourceTypeFile,
			Event:        models.AuditEventRestored,
		}

		if err := s.auditLogRepo.CreateEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to create audit log event: %w", err)
		}
	}

	return nil
}
