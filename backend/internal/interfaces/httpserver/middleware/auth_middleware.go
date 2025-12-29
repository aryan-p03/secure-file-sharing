package middleware

import (
	"context"
	"net/http"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"strings"

	"github.com/google/uuid"
)

type ctxKey string

const (
	ctxUserID ctxKey = "userID"

	bearerPrefix        = "Bearer "
	authorizationHeader = "Authorization"
)

// RequireAuth is a middleware that checks for a valid Bearer token in the Authorization header
func RequireAuth(logger domain.Logger, tokenGenerator domain.TokenGenerator) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get(authorizationHeader)
			if authHeader == "" || !strings.HasPrefix(authHeader, bearerPrefix) {
				apierrors.WriteErrorResponse(w, domainerrors.ErrUnauthorized, logger)
				return
			}

			authToken := strings.TrimPrefix(authHeader, bearerPrefix)

			claims, err := tokenGenerator.ValidateToken(authToken)
			if err != nil {
				apierrors.WriteErrorResponse(w, domainerrors.ErrUnauthorized, logger)
				return
			}

			ctx := ContextWithUserID(r.Context(), claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ContextWithUserID sets the user ID into context
func ContextWithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxUserID, userID)
}

// GetUserIDFromContext retrieves the user ID from the request context
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	return ctx.Value(ctxUserID).(uuid.UUID)
}
