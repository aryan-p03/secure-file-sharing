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
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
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

	user, err := h.userService.RegisterUser(ctx, registerRequest.Username, registerRequest.Email, registerRequest.Password, registerRequest.PublicKey, registerRequest.EncryptedPrivateKey, registerRequest.PrivateKeySalt, registerRequest.PrivateKeyIV)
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

	registerResponse := &dto.AuthResponse{
		User: dto.MeResponse{
			UserID:   user.ID.String(),
			Username: user.Username,
			Email:    user.Email,
		},
		Crypto: dto.AuthCryptoResponse{
			PublicKey:           user.PublicKey,
			EncryptedPrivateKey: user.EncryptedPrivateKey,
			PrivateKeySalt:      user.PrivateKeySalt,
			PrivateKeyIV:        user.PrivateKeyIV,
		},
	}

	response.WriteJSONResponse(w, http.StatusCreated, registerResponse, h.logger)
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

	loginResponse := &dto.AuthResponse{
		User: dto.MeResponse{
			UserID:   user.ID.String(),
			Username: user.Username,
			Email:    user.Email,
		},
		Crypto: dto.AuthCryptoResponse{
			PublicKey:           user.PublicKey,
			EncryptedPrivateKey: user.EncryptedPrivateKey,
			PrivateKeySalt:      user.PrivateKeySalt,
			PrivateKeyIV:        user.PrivateKeyIV,
		},
	}

	response.WriteJSONResponse(w, http.StatusOK, loginResponse, h.logger)
}

// RefreshAccessToken handles requests to refresh the access token
func (h *AuthHandler) RefreshAccessToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(cookies.RefreshTokenCookieName)
	if err != nil {
		h.logger.Error("failed to get refresh token cookie", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrUnauthorized, h.logger)
		return
	}

	newAccessToken, err := h.tokenService.RefreshAccessToken(cookie.Value)
	if err != nil {
		h.logger.Error("failed to refresh access token", zap.Error(err))
		response.WriteErrorResponse(w, domainerrors.ErrUnauthorized, h.logger)
		return
	}

	cookies.SetAccessTokenCookie(w, newAccessToken)
	w.WriteHeader(http.StatusNoContent)
}

// Logout handles user logout requests by clearing authentication cookies
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookies.ClearAccessTokenCookie(w)
	cookies.ClearRefreshTokenCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me handles requests to retrieve the authenticated user's information
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, err := middleware.GetClaimsFromContext(ctx)
	if err != nil {
		h.logger.Error("failed to get user claims from context", zap.Error(err))
		response.WriteErrorResponse(w, err, h.logger)
		return
	}

	meResponse := &dto.MeResponse{
		UserID:   claims.UserID.String(),
		Username: claims.Username,
		Email:    claims.Email,
	}

	response.WriteJSONResponse(w, http.StatusOK, meResponse, h.logger)
}
