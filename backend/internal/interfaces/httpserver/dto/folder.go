package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateFolderRequest struct {
	ParentID            *uuid.UUID `json:"parentId"`
	EncryptedFolderName string     `json:"encryptedFolderName"`
	EncryptedFolderKey  string     `json:"encryptedFolderKey"`
}

type FolderResponse struct {
	FolderID            uuid.UUID  `json:"folderId"`
	ParentID            *uuid.UUID `json:"parentId,omitempty"`
	EncryptedFolderName string     `json:"encryptedFolderName"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}
