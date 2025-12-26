package application

import (
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/models"
)

// TokenService handles token-related operations
type TokenService struct {
	tokenGenerator domain.TokenGenerator
}

// NewTokenService creates a new instance of TokenService
func NewTokenService(tokenGenerator domain.TokenGenerator) *TokenService {
	return &TokenService{
		tokenGenerator: tokenGenerator,
	}
}

// GenerateTokens generates access and refresh tokens
func (s *TokenService) GenerateTokens(claims models.AuthClaims) (string, string, error) {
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
func (s *TokenService) ValidateToken(tokenString string) (*models.AuthClaims, error) {
	return s.tokenGenerator.ValidateToken(tokenString)
}

// RefreshAccessToken generates a new access token using the provided refresh token
func (s *TokenService) RefreshAccessToken(refreshToken string) (string, error) {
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
