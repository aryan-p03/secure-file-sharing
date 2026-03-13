package handlers

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"

	"go.uber.org/zap"
)

// FolderHandler provides HTTP handlers for folder operations
type FolderHandler struct {
	folderService application.FolderService
	logger        domain.Logger
}

// NewFolderHandler creates a new instance of FolderHandler
func NewFolderHandler(folderService application.FolderService, logger domain.Logger) *FolderHandler {
	return &FolderHandler{
		folderService: folderService,
		logger:        logger,
	}
}

// CreateFolder handles the HTTP request to create a folder
func (h *FolderHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	var createFolderRequest dto.CreateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&createFolderRequest); err != nil {
		h.logger.Error("failed to decode create folder request body", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	if createFolderRequest.EncryptedFolderName == "" {
		h.logger.Error("encrypted folder name not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFolderNameMissing, h.logger)
		return
	}
	if createFolderRequest.EncryptedFolderKey == "" {
		h.logger.Error("encrypted folder key not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFolderKeyMissing, h.logger)
		return
	}

	folder, err := h.folderService.CreateFolder(
		ctx,
		claims.UserID,
		createFolderRequest.EncryptedFolderName,
		createFolderRequest.EncryptedFolderKey,
		createFolderRequest.ParentID,
	)
	if err != nil {
		h.logger.Error("failed to create folder", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	response.WriteJSONResponse(w, http.StatusCreated, &dto.FolderResponse{
		FolderID:            folder.ID,
		ParentID:            folder.ParentID,
		EncryptedFolderName: folder.EncryptedFolderName,
		CreatedAt:           folder.CreatedAt,
		UpdatedAt:           folder.UpdatedAt,
	}, h.logger)
}
