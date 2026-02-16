package handlers

import (
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	"secure-file-sharing/backend/internal/interfaces/httpserver/pagination"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// UserHandler provides HTTP handlers for user operations.
// This does include authentication operations, which are handled by AuthHandler.
type UserHandler struct {
	userService application.UserService
	logger      domain.Logger
}

// NewUserHandler creates a new instance of UserHandler
func NewUserHandler(userService application.UserService, logger domain.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// GetUsers handles the HTTP request to retrieve a list of users
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	paginationParams, err := pagination.GetParamsFromRequest(r)
	if err != nil {
		h.logger.Error("invalid pagination parameters", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	searchParam := r.URL.Query().Get("search")

	users, totalCount, err := h.userService.GetUsers(ctx, claims.UserID.String(), searchParam, paginationParams.PageSize, paginationParams.Offset())
	if err != nil {
		h.logger.Error("failed to retrieve users", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	userSearchListResponse := &dto.UserSearchListResponse{
		Items:      users,
		Pagination: pagination.GetPaginationResponse(paginationParams, totalCount),
	}

	response.WriteJSONResponse(w, http.StatusOK, userSearchListResponse, h.logger)
}

// GetUserPublicKey handles the HTTP request to retrieve a user's public key
func (h *UserHandler) GetUserPublicKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		h.logger.Error("invalid user id", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrUserIDInvalid, h.logger)
		return
	}

	userPublicKey, err := h.userService.GetUserPublicKey(ctx, userID.String())
	if err != nil {
		h.logger.Error("failed to get user public key", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	response.WriteJSONResponse(w, http.StatusOK, userPublicKey, h.logger)
}
