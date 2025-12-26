package domain

import "secure-file-sharing/backend/internal/domain/models"

//go:generate mockgen -source=token_generator.go -destination=../mocks/domain/token_generator_mock.go -package=domainmocks

type TokenGenerator interface {
	GenerateAccessToken(authClaims models.AuthClaims) (string, error)
	GenerateRefreshToken(authClaims models.AuthClaims) (string, error)
	ValidateToken(tokenString string) (*models.AuthClaims, error)
}
