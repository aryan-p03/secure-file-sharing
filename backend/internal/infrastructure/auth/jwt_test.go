package auth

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
		UserID:   uuid.New(),
		Username: "TestUsername",
		Email:    "TestUser@example.com",
	}

	testAccessTokenDuration  = time.Duration(15 * time.Minute)
	testRefreshTokenDuration = time.Duration(7 * 24 * time.Hour)
)

func TestNew(t *testing.T) {
	Convey("Given a secret, accessTokenDuration and refreshTokenDuration", t, func() {
		Convey("When I call New", func() {
			JWTInstance := New(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

			Convey("Then the returned JWT instance should have the correct fields", func() {
				So(string(JWTInstance.secret), ShouldEqual, testJWTSecret)
				So(JWTInstance.accessTokenDuration, ShouldEqual, testAccessTokenDuration)
				So(JWTInstance.refreshTokenDuration, ShouldEqual, testRefreshTokenDuration)
			})
		})
	})
}

func TestGenerate(t *testing.T) {
	Convey("Given a JWT instance, valid AuthClaims and a duration", t, func() {
		jwtInstance := New(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		duration := time.Duration(30 * time.Minute)

		Convey("When I call Generate", func() {
			now := time.Now()
			token, err := jwtInstance.generate(testAuthClaims, duration)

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
						return jwtInstance.secret, nil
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

func TestGenerateAccessToken(t *testing.T) {
	Convey("Given a JWT instance and valid AuthClaims", t, func() {
		jwtInstance := New(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

		Convey("When I call GenerateAccessToken", func() {
			accessToken, err := jwtInstance.GenerateAccessToken(testAuthClaims)

			Convey("Then no error should be returned and a non-empty access token should be generated", func() {
				So(err, ShouldBeNil)
				So(accessToken, ShouldNotBeEmpty)
			})
		})
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	Convey("Given a JWT instance and valid AuthClaims", t, func() {
		jwtInstance := New(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)

		Convey("When I call GenerateRefreshToken", func() {
			refreshToken, err := jwtInstance.GenerateRefreshToken(testAuthClaims)

			Convey("Then no error should be returned and a non-empty refresh token should be generated", func() {
				So(err, ShouldBeNil)
				So(refreshToken, ShouldNotBeEmpty)
			})
		})
	})
}

func TestValidateToken(t *testing.T) {
	Convey("Given a JWT instance and a valid token", t, func() {
		jwtInstance := New(testJWTSecret, testAccessTokenDuration, testRefreshTokenDuration)
		token, err := jwtInstance.generate(testAuthClaims, time.Duration(15*time.Minute))
		So(err, ShouldBeNil)

		Convey("When I call ValidateToken", func() {
			claims, err := jwtInstance.ValidateToken(token)

			Convey("Then no error should be returned and the claims should match the original AuthClaims", func() {
				So(err, ShouldBeNil)
				So(claims.UserID, ShouldEqual, testAuthClaims.UserID)
				So(claims.Username, ShouldEqual, testAuthClaims.Username)
				So(claims.Email, ShouldEqual, testAuthClaims.Email)
			})
		})

		Convey("When I call ValidateToken with an invalid JWT", func() {
			invalidToken := "invalidToken"
			claims, err := jwtInstance.ValidateToken(invalidToken)

			Convey("Then an error should be returned indicating invalid token", func() {
				So(err, ShouldNotBeNil)
				So(claims, ShouldBeNil)
			})
		})
	})
}
