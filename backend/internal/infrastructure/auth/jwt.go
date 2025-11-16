package auth

import (
	"secure-file-sharing/backend/internal/domain/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWT struct {
	secret               []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

type internalJWTClaims struct {
	models.AuthClaims
	jwt.RegisteredClaims
}

// New creates a new JWT instance
func New(secret string, accessTokenDuration, refreshTokenDuration time.Duration) *JWT {
	return &JWT{
		secret:               []byte(secret),
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
	}
}

// generate creates a JWT token with the given claims and duration
func (j *JWT) generate(authClaims models.AuthClaims, duration time.Duration) (string, error) {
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

func (j *JWT) GenerateAccessToken(authClaims models.AuthClaims) (string, error) {
	return j.generate(authClaims, j.accessTokenDuration)
}

func (j *JWT) GenerateRefreshToken(authClaims models.AuthClaims) (string, error) {
	return j.generate(authClaims, j.refreshTokenDuration)
}

func (j *JWT) ValidateToken(tokenString string) (*models.AuthClaims, error) {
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
