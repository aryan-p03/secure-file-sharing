package application

import (
	"context"
	"fmt"
	"io"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
)

//go:generate mockgen -source=file_service.go -destination=../mocks/application/file_service_mock.go -package=applicationmocks

// FileService defines the interface for file-related operations
type FileService interface {
	UploadFile(ctx context.Context, userID uuid.UUID, encryptedFileName, encryptedFileKey, fileHash string, fileSize int64, reader io.Reader) error
}

// fileService provides file related operations
type fileService struct {
	fileRepo         domain.FileRepository
	userFileRepo     domain.UserFileRepository
	fileAuditLogRepo domain.FileAuditLogRepository
	fileStorage      domain.FileStorage
	filesBucketName  string
}

// NewFileService creates a new instance of fileService
func NewFileService(fileRepo domain.FileRepository, userFileRepo domain.UserFileRepository, fileAuditLogRepo domain.FileAuditLogRepository, fileStorage domain.FileStorage, filesBucketName string) FileService {
	return &fileService{
		fileRepo:         fileRepo,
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
		Action: models.FileActionCreate,
	}

	if err := s.fileAuditLogRepo.CreateEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create file audit log event: %w", err)
	}

	return nil
}
