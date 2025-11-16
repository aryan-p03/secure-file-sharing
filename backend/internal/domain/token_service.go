package domain

import "secure-file-sharing/backend/internal/domain/models"

//go:generate mockgen -package=mocks -destination=../mocks/token_service_mock.go secure-file-sharing/backend/internal/domain TokenService

type TokenService interface {
	GenerateAccessToken(authClaims models.AuthClaims) (string, error)
	GenerateRefreshToken(authClaims models.AuthClaims) (string, error)
	ValidateToken(tokenString string) (*models.AuthClaims, error)
}
