package application

import (
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=token_service.go -destination=../mocks/application/token_service_mock.go -package=applicationmocks

// TokenService defines the interface for token-related operations
type TokenService interface {
	GenerateTokens(claims models.AuthClaims) (string, string, error)
	ValidateToken(tokenString string) (*models.AuthClaims, error)
	RefreshAccessToken(refreshToken string) (string, error)
}

// tokenService handles token-related operations
type tokenService struct {
	tokenGenerator domain.TokenGenerator
}

// NewTokenService creates a new instance of tokenService
func NewTokenService(tokenGenerator domain.TokenGenerator) *tokenService {
	return &tokenService{
		tokenGenerator: tokenGenerator,
	}
}

// GenerateTokens generates access and refresh tokens
func (s *tokenService) GenerateTokens(claims models.AuthClaims) (string, string, error) {
	accessToken, err := s.tokenGenerator.GenerateAccessToken(claims)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.tokenGenerator.GenerateRefreshToken(claims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ValidateToken validates a token and returns the claims
func (s *tokenService) ValidateToken(tokenString string) (*models.AuthClaims, error) {
	return s.tokenGenerator.ValidateToken(tokenString)
}

// RefreshAccessToken generates a new access token using the provided refresh token
func (s *tokenService) RefreshAccessToken(refreshToken string) (string, error) {
	claims, err := s.tokenGenerator.ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	newAccessToken, err := s.tokenGenerator.GenerateAccessToken(*claims)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}
