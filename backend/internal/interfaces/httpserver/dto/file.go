package dto

import (
	"time"

	"github.com/google/uuid"
)

type FileMetadataResponse struct {
	FileID            uuid.UUID  `json:"fileId"`
	EncryptedFileName string     `json:"encryptedFileName"`
	EncryptedFileKey  string     `json:"encryptedFileKey"`
	FileHash          string     `json:"fileHash"`
	SizeInBytes       int64      `json:"sizeInBytes"`
	CreatedAt         time.Time  `json:"createdAt"`
	SharedAt          time.Time  `json:"sharedAt"`
	DeletedAt         *time.Time `json:"deletedAt,omitempty"`
}

type FileMetadataListResponse struct {
	Items      []*FileMetadataResponse `json:"items"`
	Pagination *PaginationResponse     `json:"pagination"`
}

type ShareFileRequest struct {
	RecipientUserID  uuid.UUID `json:"recipientUserId"`
	EncryptedFileKey string    `json:"encryptedFileKey"`
}

type RenameFileRequest struct {
	EncryptedFileName string `json:"encryptedFileName"`
}
