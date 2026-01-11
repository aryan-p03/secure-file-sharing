package token

import (
	"secure-file-sharing/backend/internal/domain/models"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/google/uuid"
)

const (
	testJWTSecret = "jwt_secret_key"
)

var (
	testAuthClaims = models.AuthClaims{
		UserID:    uuid.New(),
		Username:  "TestUsername",
		Email:     "TestUser@example.com",
		TokenType: models.AccessToken,
	}

	testAccessTokenDuration  = time.Duration(15 * time.Minute)
	testRefreshTokenDuration = time.Duration(7 * 24 * time.Hour)
)

func TestNewTokenGenerator(t *testing.T) {
	Convey("Given a secret, accessTokenDuration and refreshTokenDuration", t, func() {
		Convey("When I call NewTokenGenerator", func() {
			jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

			Convey("Then the returned JWTTokenGenerator instance should have the correct fields", func() {
				So(string(jwtTokenGenerator.secret), ShouldEqual, testJWTSecret)
				So(jwtTokenGenerator.accessTokenDuration, ShouldEqual, testAccessTokenDuration)
				So(jwtTokenGenerator.refreshTokenDuration, ShouldEqual, testRefreshTokenDuration)
			})
		})
	})
}

func TestJWTTokenGenerator_Generate(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance, valid AuthClaims and a duration", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		duration := time.Duration(30 * time.Minute)

		Convey("When I call Generate", func() {
			now := time.Now()
			token, err := jwtTokenGenerator.generate(testAuthClaims, duration)

			Convey("Then no error should be returned", func() {
				So(err, ShouldBeNil)
			})

			Convey("And the token should contain the correct claims", func() {
				token, err := jwt.ParseWithClaims(
					token,
					&internalJWTClaims{},
					func(token *jwt.Token) (interface{}, error) {
						if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
							return nil, jwt.ErrTokenSignatureInvalid
						}
						return jwtTokenGenerator.secret, nil
					},
				)
				So(err, ShouldBeNil)

				claims, ok := token.Claims.(*internalJWTClaims)
				So(ok, ShouldBeTrue)

				So(claims.UserID, ShouldEqual, testAuthClaims.UserID)
				So(claims.Username, ShouldEqual, testAuthClaims.Username)
				So(claims.Email, ShouldEqual, testAuthClaims.Email)

				exp := claims.ExpiresAt.Time
				iss := claims.IssuedAt.Time

				So(exp.After(now.Add(duration-2*time.Second)), ShouldBeTrue)
				So(exp.Before(now.Add(duration+2*time.Second)), ShouldBeTrue)

				So(iss.Before(now.Add(2*time.Second)), ShouldBeTrue)
				So(iss.After(now.Add(-2*time.Second)), ShouldBeTrue)
			})
		})
	})
}

func TestJWTTokenGenerator_GenerateAccessToken(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance and valid AuthClaims", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

		Convey("When I call GenerateAccessToken", func() {
			accessToken, err := jwtTokenGenerator.GenerateAccessToken(testAuthClaims)
			Convey("Then no error should be returned and a non-empty access token should be generated", func() {
				So(err, ShouldBeNil)
				So(accessToken, ShouldNotBeEmpty)
			})
		})
	})
}

func TestJWTTokenGenerator_GenerateRefreshToken(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance and valid AuthClaims", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

		Convey("When I call GenerateRefreshToken", func() {
			refreshToken, err := jwtTokenGenerator.GenerateRefreshToken(testAuthClaims)

			Convey("Then no error should be returned and a non-empty refresh token should be generated", func() {
				So(err, ShouldBeNil)
				So(refreshToken, ShouldNotBeEmpty)
			})
		})
	})
}

func TestJWTTokenGenerator_ValidateAccessToken(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance and a valid access token", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		testAuthClaims.TokenType = models.AccessToken
		token, err := jwtTokenGenerator.generate(testAuthClaims, testAccessTokenDuration)
		So(err, ShouldBeNil)

		Convey("When I call ValidateAccessToken", func() {
			claims, err := jwtTokenGenerator.ValidateAccessToken(token)

			Convey("Then no error should be returned and the claims should match the original AuthClaims", func() {
				So(err, ShouldBeNil)
				So(claims.UserID, ShouldEqual, testAuthClaims.UserID)
				So(claims.Username, ShouldEqual, testAuthClaims.Username)
				So(claims.Email, ShouldEqual, testAuthClaims.Email)
				So(claims.TokenType, ShouldEqual, models.AccessToken)
			})
		})

		Convey("When I call ValidateAccessToken with a refresh token", func() {
			testAuthClaims.TokenType = models.RefreshToken
			refreshToken, err := jwtTokenGenerator.generate(testAuthClaims, testRefreshTokenDuration)
			So(err, ShouldBeNil)

			claims, err := jwtTokenGenerator.ValidateAccessToken(refreshToken)

			Convey("Then an error should be returned indicating invalid claims", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, jwt.ErrTokenInvalidClaims)
				So(claims, ShouldBeNil)
			})
		})
	})
}

func TestJWTTokenGenerator_ValidateRefreshToken(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance and a valid refresh token", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		testAuthClaims.TokenType = models.RefreshToken
		token, err := jwtTokenGenerator.generate(testAuthClaims, testRefreshTokenDuration)
		So(err, ShouldBeNil)

		Convey("When I call ValidateRefreshToken", func() {
			claims, err := jwtTokenGenerator.ValidateRefreshToken(token)

			Convey("Then no error should be returned and the claims should match the original AuthClaims", func() {
				So(err, ShouldBeNil)
				So(claims.UserID, ShouldEqual, testAuthClaims.UserID)
				So(claims.Username, ShouldEqual, testAuthClaims.Username)
				So(claims.Email, ShouldEqual, testAuthClaims.Email)
				So(claims.TokenType, ShouldEqual, models.RefreshToken)
			})
		})

		Convey("When I call ValidateRefreshToken with an access token", func() {
			testAuthClaims.TokenType = models.AccessToken
			accessToken, err := jwtTokenGenerator.generate(testAuthClaims, testAccessTokenDuration)
			So(err, ShouldBeNil)

			claims, err := jwtTokenGenerator.ValidateRefreshToken(accessToken)

			Convey("Then an error should be returned indicating invalid claims", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, jwt.ErrTokenInvalidClaims)
				So(claims, ShouldBeNil)
			})
		})
	})
}

func TestJWTTokenGenerator_ValidateToken(t *testing.T) {
	Convey("Given a JWTTokenGenerator instance and a valid token", t, func() {
		jwtTokenGenerator := NewTokenGenerator(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		token, err := jwtTokenGenerator.generate(testAuthClaims, time.Duration(15*time.Minute))
		So(err, ShouldBeNil)

		Convey("When I call ValidateToken", func() {
			claims, err := jwtTokenGenerator.validateToken(token)
			Convey("Then no error should be returned and the claims should match the original AuthClaims", func() {
				So(err, ShouldBeNil)
				So(claims.UserID, ShouldEqual, testAuthClaims.UserID)
				So(claims.Username, ShouldEqual, testAuthClaims.Username)
				So(claims.Email, ShouldEqual, testAuthClaims.Email)
			})
		})

		Convey("When I call ValidateToken with an invalid JWT", func() {
			invalidToken := "invalidToken"
			claims, err := jwtTokenGenerator.validateToken(invalidToken)

			Convey("Then an error should be returned indicating invalid token", func() {
				So(err, ShouldNotBeNil)
				So(claims, ShouldBeNil)
			})
		})
	})
}
