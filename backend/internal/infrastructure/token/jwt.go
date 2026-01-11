package token

import (
	"secure-file-sharing/backend/internal/domain/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type jwtTokenGenerator struct {
	secret               []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

type internalJWTClaims struct {
	models.AuthClaims
	jwt.RegisteredClaims
}

// New creates a new jwtTokenGenerator instance
func NewTokenGenerator(secret string, accessTokenDuration, refreshTokenDuration time.Duration) *jwtTokenGenerator {
	return &jwtTokenGenerator{
		secret:               []byte(secret),
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
	}
}

// generate creates a JWT token with the given claims and duration
func (j *jwtTokenGenerator) generate(authClaims models.AuthClaims, duration time.Duration) (string, error) {
	claims := internalJWTClaims{
		AuthClaims: authClaims,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *jwtTokenGenerator) GenerateAccessToken(authClaims models.AuthClaims) (string, error) {
	authClaims.TokenType = models.AccessToken
	return j.generate(authClaims, j.accessTokenDuration)
}

func (j *jwtTokenGenerator) GenerateRefreshToken(authClaims models.AuthClaims) (string, error) {
	authClaims.TokenType = models.RefreshToken
	return j.generate(authClaims, j.refreshTokenDuration)
}

func (j *jwtTokenGenerator) ValidateAccessToken(tokenString string) (*models.AuthClaims, error) {
	claims, err := j.validateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != models.AccessToken {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func (j *jwtTokenGenerator) ValidateRefreshToken(tokenString string) (*models.AuthClaims, error) {
	claims, err := j.validateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != models.RefreshToken {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

// validateToken validates a JWT token and returns the claims
func (j *jwtTokenGenerator) validateToken(tokenString string) (*models.AuthClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&internalJWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return j.secret, nil
		},
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*internalJWTClaims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return &claims.AuthClaims, nil
}
