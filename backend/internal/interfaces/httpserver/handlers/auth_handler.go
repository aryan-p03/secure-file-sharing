package handlers

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/cookies"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"

	"go.uber.org/zap"
)

// AuthHandler provides HTTP handlers for login, registration, and token management
type AuthHandler struct {
	userService  application.UserService
	tokenService application.TokenService
	logger       domain.Logger
}

// NewAuthHandler creates a new instance of AuthHandler
func NewAuthHandler(userService application.UserService, tokenService application.TokenService, logger domain.Logger) *AuthHandler {
	return &AuthHandler{
		userService:  userService,
		tokenService: tokenService,
		logger:       logger,
	}
}

// Register handles user registration requests
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var registerRequest dto.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&registerRequest); err != nil {
		h.logger.Error("failed to decode register request", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	user, err := h.userService.RegisterUser(ctx, registerRequest.Username, registerRequest.Email, registerRequest.Password, registerRequest.PublicKey, registerRequest.EncryptedPrivateKey)
	if err != nil {
		h.logger.Error("failed to register user", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	claims := models.AuthClaims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	accessToken, refreshToken, err := h.tokenService.GenerateTokens(claims)
	if err != nil {
		h.logger.Error("failed to generate tokens", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	cookies.SetAccessTokenCookie(w, accessToken)
	cookies.SetRefreshTokenCookie(w, refreshToken)

	w.WriteHeader(http.StatusCreated)
}

// Login handles user login requests
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var loginRequest dto.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&loginRequest); err != nil {
		h.logger.Error("failed to decode login request", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	user, err := h.userService.LoginUser(ctx, loginRequest.Username, loginRequest.Password)
	if err != nil {
		h.logger.Error("failed to login user", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	claims := models.AuthClaims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	accessToken, refreshToken, err := h.tokenService.GenerateTokens(claims)
	if err != nil {
		h.logger.Error("failed to generate tokens", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	cookies.SetAccessTokenCookie(w, accessToken)
	cookies.SetRefreshTokenCookie(w, refreshToken)

	w.WriteHeader(http.StatusOK)
}

// RefreshAccessToken handles requests to refresh the access token
func (h *AuthHandler) RefreshAccessToken(w http.ResponseWriter, r *http.Request) {
	var refreshTokenRequest dto.RefreshTokenRequest

	if err := json.NewDecoder(r.Body).Decode(&refreshTokenRequest); err != nil {
		h.logger.Error("failed to decode refresh token request", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrInvalidRequestBody, h.logger)
		return
	}

	newAccessToken, err := h.tokenService.RefreshAccessToken(refreshTokenRequest.RefreshToken)
	if err != nil {
		h.logger.Error("failed to refresh access token", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrUnauthorized, h.logger)
		return
	}

	cookies.SetAccessTokenCookie(w, newAccessToken)

	w.WriteHeader(http.StatusNoContent)
}
