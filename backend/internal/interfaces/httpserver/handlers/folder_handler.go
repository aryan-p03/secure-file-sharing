package handlers

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	"secure-file-sharing/backend/internal/interfaces/httpserver/pagination"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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

// GetFolder handles the HTTP request to get a folder by ID
func (h *FolderHandler) GetFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "folderId"))
	if err != nil {
		h.logger.Error("invalid folder id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFolderIDInvalid, h.logger)
		return
	}

	sharedFolder, err := h.folderService.GetFolder(ctx, claims.UserID, folderID)
	if err != nil {
		h.logger.Error("failed to get folder", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	response.WriteJSONResponse(w, http.StatusOK, &dto.FolderMetadataResponse{
		FolderID:            sharedFolder.Folder.ID,
		ParentID:            sharedFolder.Folder.ParentID,
		EncryptedFolderName: sharedFolder.Folder.EncryptedFolderName,
		EncryptedFolderKey:  sharedFolder.EncryptedKey,
		CreatedAt:           sharedFolder.Folder.CreatedAt,
		DeletedAt:           sharedFolder.Folder.DeletedAt,
	}, h.logger)
}

// GetFolders handles the HTTP request to list folders by parent
func (h *FolderHandler) GetFolders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	scopeParam := models.Scope(r.URL.Query().Get("scope"))
	if scopeParam == "" {
		scopeParam = models.ScopeOwned
	}
	if !scopeParam.IsValid() {
		h.logger.Error("invalid folder scope parameter", zap.String("scope", scopeParam.String()))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidScopeParam, h.logger)
		return
	}

	parentIDParam := r.URL.Query().Get("parentId")
	var parentID *string
	if parentIDParam != "" {
		if _, err := uuid.Parse(parentIDParam); err != nil {
			h.logger.Error("invalid parent folder id", zap.Error(err))
			response.WriteErrorResponse(w, domainerrors.ErrParentFolderIDInvalid, h.logger)
			return
		}
		parentID = &parentIDParam
	}

	paginationParams, err := pagination.GetParamsFromRequest(r)
	if err != nil {
		h.logger.Error("invalid pagination parameters", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	sharedFolders, totalCount, err := h.folderService.GetFolders(ctx, claims.UserID, parentID, scopeParam, paginationParams.PageSize, paginationParams.Offset())
	if err != nil {
		h.logger.Error("failed to get folders", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	folderMetadataList := make([]*dto.FolderMetadataResponse, 0, len(sharedFolders))
	for _, sharedFolder := range sharedFolders {
		folderMetadataList = append(folderMetadataList, &dto.FolderMetadataResponse{
			FolderID:            sharedFolder.Folder.ID,
			ParentID:            sharedFolder.Folder.ParentID,
			EncryptedFolderName: sharedFolder.Folder.EncryptedFolderName,
			EncryptedFolderKey:  sharedFolder.EncryptedKey,
			CreatedAt:           sharedFolder.Folder.CreatedAt,
			DeletedAt:           sharedFolder.Folder.DeletedAt,
		})
	}

	folderMetadataListResponse := &dto.FolderMetadataListResponse{
		Items:      folderMetadataList,
		Pagination: pagination.GetPaginationResponse(paginationParams, totalCount),
	}

	response.WriteJSONResponse(w, http.StatusOK, folderMetadataListResponse, h.logger)
}

// RenameFolder handles the HTTP request to patch an encrypted folder name.
func (h *FolderHandler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "folderId"))
	if err != nil {
		h.logger.Error("invalid folder id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFolderIDInvalid, h.logger)
		return
	}

	var renameFolderRequest dto.RenameFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&renameFolderRequest); err != nil {
		h.logger.Error("failed to decode rename folder request body", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	if renameFolderRequest.EncryptedFolderName == "" {
		h.logger.Error("encrypted folder name not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFolderNameMissing, h.logger)
		return
	}

	if err := h.folderService.RenameFolder(ctx, claims.UserID, folderID, renameFolderRequest.EncryptedFolderName); err != nil {
		h.logger.Error("failed to rename folder", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
