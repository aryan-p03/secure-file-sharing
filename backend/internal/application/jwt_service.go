package application

import (
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/models"
)

// JWTService handles JWT operations
type JWTService struct {
	tokenService domain.TokenService
}

// NewJWTService creates a new instance of JWTService
func NewJWTService(tokenService domain.TokenService) *JWTService {
	return &JWTService{
		tokenService: tokenService,
	}
}

// GenerateTokens generates access and refresh tokens
func (s *JWTService) GenerateTokens(claims models.AuthClaims) (string, string, error) {
	accessToken, err := s.tokenService.GenerateAccessToken(claims)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(claims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *JWTService) ValidateToken(tokenString string) (*models.AuthClaims, error) {
	return s.tokenService.ValidateToken(tokenString)
}

// RefreshAccessToken generates a new access token using the provided refresh token
func (s *JWTService) RefreshAccessToken(refreshToken string) (string, error) {
	claims, err := s.tokenService.ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	newAccessToken, err := s.tokenService.GenerateAccessToken(*claims)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}
