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

type RenameFolderRequest struct {
	EncryptedFolderName string `json:"encryptedFolderName"`
}

type FolderResponse struct {
	FolderID            uuid.UUID  `json:"folderId"`
	ParentID            *uuid.UUID `json:"parentId,omitempty"`
	EncryptedFolderName string     `json:"encryptedFolderName"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

type FolderMetadataResponse struct {
	FolderID            uuid.UUID  `json:"folderId"`
	ParentID            *uuid.UUID `json:"parentId,omitempty"`
	EncryptedFolderName string     `json:"encryptedFolderName"`
	EncryptedFolderKey  string     `json:"encryptedFolderKey"`
	CreatedAt           time.Time  `json:"createdAt"`
	DeletedAt           *time.Time `json:"deletedAt,omitempty"`
}

type FolderMetadataListResponse struct {
	Items      []*FolderMetadataResponse `json:"items"`
	Pagination *PaginationResponse       `json:"pagination"`
}
