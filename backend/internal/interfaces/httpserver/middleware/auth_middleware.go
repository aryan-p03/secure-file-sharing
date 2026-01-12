package middleware

import (
	"context"
	"net/http"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/cookies"
	"secure-file-sharing/backend/internal/interfaces/httpserver/response"
	"strings"

	"github.com/google/uuid"
)

type ctxKey string

const (
	ctxUserID ctxKey = "userID"

	bearerPrefix        = "Bearer "
	authorizationHeader = "Authorization"
)

// RequireAuth is a middleware that ensures the request is authenticated
func RequireAuth(logger domain.Logger, tokenGenerator domain.TokenGenerator) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authToken := extractAccessToken(r)
			if authToken == "" {
				response.WriteErrorResponse(w, domainerrors.ErrUnauthorized, logger)
				return
			}

			claims, err := tokenGenerator.ValidateAccessToken(authToken)
			if err != nil {
				response.WriteErrorResponse(w, domainerrors.ErrUnauthorized, logger)
				return
			}

			ctx := ContextWithUserID(r.Context(), claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractAccessToken extracts the access token the request.
// It first checks the Authorization header for a Bearer token.
// If not found, it checks for an "access_token" cookie.
func extractAccessToken(r *http.Request) string {
	authHeader := r.Header.Get(authorizationHeader)
	if authHeader != "" && strings.HasPrefix(authHeader, bearerPrefix) {
		return strings.TrimPrefix(authHeader, bearerPrefix)
	}

	cookie, err := r.Cookie(cookies.AccessTokenCookieName)
	if err == nil {
		return cookie.Value
	}

	return ""
}

// ContextWithUserID sets the user ID into context
func ContextWithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxUserID, userID)
}

// GetUserIDFromContext retrieves the user ID from the request context
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	return ctx.Value(ctxUserID).(uuid.UUID)
}
