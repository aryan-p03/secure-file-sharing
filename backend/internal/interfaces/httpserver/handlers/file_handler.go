package handlers

import (
	"errors"
	"io"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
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
	userID := middleware.GetUserIDFromContext(ctx)

	r.Body = http.MaxBytesReader(w, r.Body, MaxFileSize)

	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			h.logger.Error("uploaded file size exceeds the maximum limit", zap.Error(err))
			apierrors.WriteErrorResponse(w, domainerrors.ErrFileSizeTooLarge, h.logger)
			return
		}

		h.logger.Error("failed to parse multipart form", zap.Error(err))
		apierrors.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil || file == nil || header == nil || header.Size <= 0 {
		h.logger.Error("file is missing from form", zap.Error(err))
		apierrors.WriteErrorResponse(w, domainerrors.ErrFileMissing, h.logger)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			h.logger.Error("failed to close uploaded file", zap.Error(cerr))
		}
	}()

	encryptedFileName := r.FormValue("encrypted_file_name")
	encryptedFileKey := r.FormValue("encrypted_file_key")
	fileHash := r.FormValue("file_hash")

	if encryptedFileName == "" {
		h.logger.Error("encrypted file name not provided")
		apierrors.WriteErrorResponse(w, domainerrors.ErrEncryptedFileNameMissing, h.logger)
		return
	}
	if encryptedFileKey == "" {
		h.logger.Error("encrypted file key not provided")
		apierrors.WriteErrorResponse(w, domainerrors.ErrEncryptedFileKeyMissing, h.logger)
		return
	}
	if fileHash == "" {
		h.logger.Error("file hash not provided")
		apierrors.WriteErrorResponse(w, domainerrors.ErrFileHashMissing, h.logger)
		return
	}

	if err := h.fileService.UploadFile(ctx, userID, encryptedFileName, encryptedFileKey, fileHash, header.Size, file); err != nil {
		h.logger.Error("failed to upload file", zap.Error(err))
		apierrors.WriteErrorResponse(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// DownloadFile handles the file download HTTP request
func (h *FileHandler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.GetUserIDFromContext(ctx)

	fileID, err := uuid.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		h.logger.Error("invalid file id", zap.Error(err))
		apierrors.WriteErrorResponse(w, domainerrors.ErrFileIDInvalid, h.logger)
		return
	}

	encryptedFileName, fileSizeInBytes, fileReader, err := h.fileService.DownloadFile(ctx, userID, fileID)
	if err != nil {
		h.logger.Error("failed to download file", zap.Error(err))
		apierrors.WriteErrorResponse(w, err, h.logger)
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
