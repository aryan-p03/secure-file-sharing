package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	"secure-file-sharing/backend/internal/interfaces/httpserver/pagination"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	MaxFileSize = 100 << 20 // 100 MB
)

// FileHandler provides HTTP handlers for file operations
type FileHandler struct {
	fileService application.FileService
	logger      domain.Logger
}

// NewFileHandler creates a new instance of FileHandler
func NewFileHandler(fileService application.FileService, logger domain.Logger) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		logger:      logger,
	}
}

// UploadFile handles the file upload HTTP request
func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxFileSize)

	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			h.logger.Error("uploaded file size exceeds the maximum limit", zap.Error(err))
			response.WriteErrorResponse(w, domainerrors.ErrFileSizeTooLarge, h.logger)
			return
		}

		h.logger.Error("failed to parse multipart form", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil || file == nil || header == nil || header.Size <= 0 {
		h.logger.Error("file is missing from form", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileMissing, h.logger)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			h.logger.Error("failed to close uploaded file", zap.Error(cerr))
		}
	}()

	encryptedFileName := r.FormValue("encryptedFileName")
	encryptedFileKey := r.FormValue("encryptedFileKey")
	fileHash := r.FormValue("fileHash")
	folderIDParam := r.FormValue("folderId")

	if encryptedFileName == "" {
		h.logger.Error("encrypted file name not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFileNameMissing, h.logger)
		return
	}
	if encryptedFileKey == "" {
		h.logger.Error("encrypted file key not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFileKeyMissing, h.logger)
		return
	}
	if fileHash == "" {
		h.logger.Error("file hash not provided")
		response.WriteErrorResponse(w, domainerrors.ErrFileHashMissing, h.logger)
		return
	}

	var folderID *uuid.UUID
	if folderIDParam != "" {
		parsedFolderID, err := uuid.Parse(folderIDParam)
		if err != nil {
			h.logger.Error("invalid folder id", zap.Error(err))
			response.WriteErrorResponse(w, domainerrors.ErrFolderIDInvalid, h.logger)
			return
		}
		folderID = &parsedFolderID
	}

	if err := h.fileService.UploadFile(ctx, claims.UserID, folderID, encryptedFileName, encryptedFileKey, fileHash, header.Size, file); err != nil {
		h.logger.Error("failed to upload file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// DownloadFile handles the file download HTTP request
func (h *FileHandler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	encryptedFileName, fileSizeInBytes, fileReader, err := h.fileService.DownloadFile(ctx, claims.UserID, fileID)
	if err != nil {
		h.logger.Error("failed to download file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}
	defer func() {
		if err := fileReader.Close(); err != nil {
			h.logger.Error("failed to close file reader", zap.Error(err))
		}
	}()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(fileSizeInBytes, 10))
	w.Header().Set("Content-Disposition", "attachment; filename=\""+encryptedFileName+"\"")

	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, fileReader); err != nil {
		h.logger.Error("failed to write file to response", zap.Error(err))
		return
	}
}

func (h *FileHandler) GetFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	sharedFile, err := h.fileService.GetFile(ctx, claims.UserID, fileID)
	if err != nil {
		h.logger.Error("failed to get file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileMetadataResponse := &dto.FileMetadataResponse{
		FileID:            sharedFile.File.ID,
		EncryptedFileName: sharedFile.File.EncryptedFileName,
		EncryptedFileKey:  sharedFile.EncryptedKey,
		FileHash:          sharedFile.File.FileHash,
		SizeInBytes:       sharedFile.File.SizeInBytes,
		CreatedAt:         sharedFile.File.CreatedAt,
		SharedAt:          sharedFile.SharedAt,
		DeletedAt:         sharedFile.File.DeletedAt,
	}

	response.WriteJSONResponse(w, http.StatusOK, fileMetadataResponse, h.logger)
}

func (h *FileHandler) GetFiles(w http.ResponseWriter, r *http.Request) {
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
		h.logger.Error("invalid scope parameter", zap.String("scope", scopeParam.String()))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidScopeParam, h.logger)
		return
	}

	folderIDParam := r.URL.Query().Get("folderId")
	var folderID *string
	if folderIDParam != "" {
		if _, err := uuid.Parse(folderIDParam); err != nil {
			h.logger.Error("invalid folder id", zap.Error(err))
			response.WriteErrorResponse(w, domainerrors.ErrFolderIDInvalid, h.logger)
			return
		}
		folderID = &folderIDParam
	}

	paginationParams, err := pagination.GetParamsFromRequest(r)
	if err != nil {
		h.logger.Error("invalid pagination parameters", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	sharedFiles, totalCount, err := h.fileService.GetFiles(ctx, claims.UserID, folderID, scopeParam, paginationParams.PageSize, paginationParams.Offset())
	if err != nil {
		h.logger.Error("failed to get files", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileMetadataList := make([]*dto.FileMetadataResponse, 0, len(sharedFiles))
	for _, sharedFile := range sharedFiles {
		fileMetadataList = append(fileMetadataList, &dto.FileMetadataResponse{
			FileID:            sharedFile.File.ID,
			EncryptedFileName: sharedFile.File.EncryptedFileName,
			EncryptedFileKey:  sharedFile.EncryptedKey,
			FileHash:          sharedFile.File.FileHash,
			SizeInBytes:       sharedFile.File.SizeInBytes,
			CreatedAt:         sharedFile.File.CreatedAt,
			SharedAt:          sharedFile.SharedAt,
			DeletedAt:         sharedFile.File.DeletedAt,
		})
	}

	fileMetadataListResponse := &dto.FileMetadataListResponse{
		Items:      fileMetadataList,
		Pagination: pagination.GetPaginationResponse(paginationParams, totalCount),
	}

	response.WriteJSONResponse(w, http.StatusOK, fileMetadataListResponse, h.logger)
}

func (h *FileHandler) GetFileShares(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	paginationParams, err := pagination.GetParamsFromRequest(r)
	if err != nil {
		h.logger.Error("invalid pagination parameters", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileShares, totalCount, err := h.fileService.GetFileShares(ctx, claims.UserID, fileID, paginationParams.PageSize, paginationParams.Offset())
	if err != nil {
		h.logger.Error("failed to get file shares", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileShareResponseList := make([]*dto.FileShareResponse, 0, len(fileShares))
	for _, fileShare := range fileShares {
		fileShareResponseList = append(fileShareResponseList, &dto.FileShareResponse{
			UserID:   fileShare.UserID,
			Username: fileShare.Username,
			Email:    fileShare.Email,
			SharedAt: fileShare.SharedAt,
		})
	}

	fileShareListResponse := &dto.FileShareListResponse{
		Items:      fileShareResponseList,
		Pagination: pagination.GetPaginationResponse(paginationParams, totalCount),
	}

	response.WriteJSONResponse(w, http.StatusOK, fileShareListResponse, h.logger)
}

func (h *FileHandler) ShareFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	var shareFileRequest dto.ShareFileRequest
	if err := json.NewDecoder(r.Body).Decode(&shareFileRequest); err != nil {
		h.logger.Error("failed to decode share file request body", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	if shareFileRequest.RecipientUserID == uuid.Nil {
		h.logger.Error("recipient user id is missing")
		response.WriteErrorResponse(w, domainerrors.ErrRecipientMissing, h.logger)
		return
	}

	if shareFileRequest.EncryptedFileKey == "" {
		h.logger.Error("encrypted file key is missing")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFileKeyMissing, h.logger)
		return
	}

	if err := h.fileService.ShareFile(ctx, claims.UserID, fileID, shareFileRequest.RecipientUserID, shareFileRequest.EncryptedFileKey); err != nil {
		h.logger.Error("failed to share file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FileHandler) UnshareFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	recipientUserID, err := uuid.Parse(chi.URLParam(r, "recipientUserId"))
	if err != nil {
		h.logger.Error("invalid recipient user id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrRecipientUserIDInvalid, h.logger)
		return
	}

	if err := h.fileService.UnshareFile(ctx, claims.UserID, fileID, recipientUserID); err != nil {
		h.logger.Error("failed to unshare file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	if err := h.fileService.DeleteFile(ctx, claims.UserID, fileID); err != nil {
		h.logger.Error("failed to delete file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FileHandler) RestoreFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	if err := h.fileService.RestoreFile(ctx, claims.UserID, fileID); err != nil {
		h.logger.Error("failed to restore file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FileHandler) RenameFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	var renameFileRequest dto.RenameFileRequest
	if err := json.NewDecoder(r.Body).Decode(&renameFileRequest); err != nil {
		h.logger.Error("failed to decode rename file request body", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	if renameFileRequest.EncryptedFileName == "" {
		h.logger.Error("encrypted file name not provided")
		response.WriteErrorResponse(w, domainerrors.ErrEncryptedFileNameMissing, h.logger)
		return
	}

	if err := h.fileService.RenameFile(ctx, claims.UserID, fileID, renameFileRequest.EncryptedFileName); err != nil {
		h.logger.Error("failed to rename file", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
