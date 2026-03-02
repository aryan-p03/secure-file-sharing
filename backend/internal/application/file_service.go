package application

import (
	"context"
	"fmt"
	"io"
	"secure-file-sharing/backend/internal/application/dto"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
)

//go:generate mockgen -source=file_service.go -destination=../mocks/application/file_service_mock.go -package=applicationmocks

// FileService defines the interface for file-related operations
type FileService interface {
	UploadFile(ctx context.Context, userID uuid.UUID, encryptedFileName, encryptedFileKey, fileHash string, fileSize int64, reader io.Reader) error
	DownloadFile(ctx context.Context, userID, fileID uuid.UUID) (string, int64, io.ReadCloser, error)
	GetFile(ctx context.Context, userID, fileID uuid.UUID) (*dto.FileWithKey, error)
	GetFiles(ctx context.Context, userID uuid.UUID, scope models.FileScope, limit, offset int) ([]*dto.FileWithKey, int, error)
	GetFileShares(ctx context.Context, userID, fileID uuid.UUID, limit, offset int) ([]*models.FileShare, int, error)
	ShareFile(ctx context.Context, userID, fileID, recipientUserID uuid.UUID, encryptedFileKey string) error
	UnshareFile(ctx context.Context, ownerID, fileID, recipientUserID uuid.UUID) error
	DeleteFile(ctx context.Context, userID, fileID uuid.UUID) error
	RestoreFile(ctx context.Context, userID, fileID uuid.UUID) error
}

// fileService provides file related operations
type fileService struct {
	fileRepo         domain.FileRepository
	userRepo         domain.UserRepository
	userFileRepo     domain.UserFileRepository
	fileAuditLogRepo domain.FileAuditLogRepository
	fileStorage      domain.FileStorage
	filesBucketName  string
}

// NewFileService creates a new instance of fileService
func NewFileService(fileRepo domain.FileRepository, userRepo domain.UserRepository, userFileRepo domain.UserFileRepository, fileAuditLogRepo domain.FileAuditLogRepository, fileStorage domain.FileStorage, filesBucketName string) FileService {
	return &fileService{
		fileRepo:         fileRepo,
		userRepo:         userRepo,
		userFileRepo:     userFileRepo,
		fileAuditLogRepo: fileAuditLogRepo,
		fileStorage:      fileStorage,
		filesBucketName:  filesBucketName,
	}
}

// UploadFile handles the uploading of a file and storing its metadata
func (s *fileService) UploadFile(ctx context.Context, userID uuid.UUID, encryptedFileName, encryptedFileKey, fileHash string, fileSize int64, reader io.Reader) error {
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
		EncryptedFileName: encryptedFileName,
		ObjectName:        objectName,
		FileHash:          fileHash,
		SizeInBytes:       fileSize,
	}

	if err := s.fileRepo.CreateFile(ctx, file); err != nil {
		return fmt.Errorf("failed to create file record: %w", err)
	}

	// Shared_At is set when inserting into the database
	userFile := &models.UserFile{
		UserID:           userID,
		FileID:           fileID,
		EncryptedFileKey: encryptedFileKey,
	}

	// File must be shared with the owner upon upload
	if err := s.userFileRepo.CreateUserFile(ctx, userFile); err != nil {
		return fmt.Errorf("failed to create user file record: %w", err)
	}

	// Created_At is set when inserting into the database
	event := &models.FileAuditLog{
		ID:     uuid.New(),
		UserID: userID,
		FileID: fileID,
		Event:  models.FileAuditEventUploaded,
	}

	if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create file audit log event: %w", err)
	}

	return nil
}

// DownloadFile handles the downloading of a file
func (s *fileService) DownloadFile(ctx context.Context, userID, fileID uuid.UUID) (string, int64, io.ReadCloser, error) {
	userAccess, err := s.userFileRepo.CheckUserFileExists(ctx, userID.String(), fileID.String())
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to check user file access: %w", err)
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
	event := &models.FileAuditLog{
		ID:     uuid.New(),
		UserID: userID,
		FileID: fileID,
		Event:  models.FileAuditEventDownloaded,
	}

	if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
		return "", 0, nil, fmt.Errorf("failed to create file audit log event: %w", err)
	}

	return encryptedFileName, sizeInBytes, fileReader, nil
}

// GetFile retrieves a file's metadata and the encrypted file key for a user
func (s *fileService) GetFile(ctx context.Context, userID, fileID uuid.UUID) (*dto.FileWithKey, error) {
	file, encryptedFileKey, sharedAt, err := s.userFileRepo.GetFileWithKeyForUser(ctx, userID.String(), fileID.String())
	if err != nil {
		if err == domainerrors.ErrUserFileNotFound {
			return nil, domainerrors.ErrFileAccessDenied
		}
		return nil, fmt.Errorf("failed to get user file with key: %w", err)
	}

	return &dto.FileWithKey{
		File:             file,
		EncryptedFileKey: encryptedFileKey,
		SharedAt:         sharedAt,
	}, nil
}

// GetFiles retrieves a list of files' metadata and their encrypted file keys for a user.
// The scope parameter determines whether to retrieve owned, shared, or deleted files.
func (s *fileService) GetFiles(ctx context.Context, userID uuid.UUID, scope models.FileScope, limit, offset int) ([]*dto.FileWithKey, int, error) {
	files, encryptedFileKeys, sharedAts, totalCount, err := s.userFileRepo.GetFilesWithKeysForUser(ctx, userID.String(), scope, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user files with keys: %w", err)
	}

	var filesWithKeys []*dto.FileWithKey
	for i, file := range files {
		filesWithKeys = append(filesWithKeys, &dto.FileWithKey{
			File:             file,
			EncryptedFileKey: encryptedFileKeys[i],
			SharedAt:         sharedAts[i],
		})
	}

	return filesWithKeys, totalCount, nil
}

// GetFileShares retrieves a list of users with whom a file is shared with, excluding the owner.
func (s *fileService) GetFileShares(ctx context.Context, userID, fileID uuid.UUID, limit, offset int) ([]*models.FileShare, int, error) {
	isFileOwner, err := s.fileRepo.CheckUserOwnsFile(ctx, userID.String(), fileID.String())
	if err != nil {
		return nil, 0, fmt.Errorf("failed to check file ownership: %w", err)
	}
	if !isFileOwner {
		return nil, 0, domainerrors.ErrFileAccessDenied
	}

	fileShares, totalCount, err := s.userFileRepo.GetSharesForFile(ctx, fileID.String(), limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get file shares: %w", err)
	}

	return fileShares, totalCount, nil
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

	alreadyShared, err := s.userFileRepo.CheckUserFileExists(ctx, recipientUserID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to check if file already shared: %w", err)
	}
	if alreadyShared {
		return domainerrors.ErrFileAlreadySharedWithUser
	}

	// Shared_At is set when inserting into the database
	userFile := &models.UserFile{
		UserID:           recipientUserID,
		FileID:           fileID,
		EncryptedFileKey: encryptedFileKey,
	}

	if err := s.userFileRepo.CreateUserFile(ctx, userFile); err != nil {
		return fmt.Errorf("failed to create user file record: %w", err)
	}

	// Created_At is set when inserting into the database
	event := &models.FileAuditLog{
		ID:     uuid.New(),
		UserID: userID,
		FileID: fileID,
		Event:  models.FileAuditEventShared,
	}

	if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create file audit log event: %w", err)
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

	deleted, err := s.userFileRepo.DeleteUserFile(ctx, recipientUserID.String(), fileID.String())
	if err != nil {
		return fmt.Errorf("failed to delete user file record: %w", err)
	}
	if !deleted {
		return domainerrors.ErrFileNotSharedWithUser
	}

	// Created_At is set when inserting into the database
	event := &models.FileAuditLog{
		ID:     uuid.New(),
		UserID: ownerID,
		FileID: fileID,
		Event:  models.FileAuditEventUnshared,
	}

	if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create file audit log event: %w", err)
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
		event := &models.FileAuditLog{
			ID:     uuid.New(),
			UserID: userID,
			FileID: fileID,
			Event:  models.FileAuditEventDeleted,
		}

		if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to create file audit log event: %w", err)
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
		event := &models.FileAuditLog{
			ID:     uuid.New(),
			UserID: userID,
			FileID: fileID,
			Event:  models.FileAuditEventRestored,
		}

		if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to create file audit log event: %w", err)
		}
	}

	return nil
}
