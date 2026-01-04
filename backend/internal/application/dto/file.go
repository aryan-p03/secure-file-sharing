package dto

import (
	"secure-file-sharing/backend/internal/domain/models"
	"time"
)

// FileWithKey represents file metadata along with the encrypted file key and shared timestamp
type FileWithKey struct {
	File             *models.File
	EncryptedFileKey string
	SharedAt         time.Time
}
