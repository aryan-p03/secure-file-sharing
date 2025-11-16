package application

import (
	"errors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

const (
	testAccessToken  = "testAccessToken"
	testRefreshToken = "testRefreshToken"
)

var (
	testAuthClaims = models.AuthClaims{
		UserID:   uuid.New(),
		Username: "TestUsername",
		Email:    "TestUser@example.com",
	}

	errTokenGenerationFailed = errors.New("token generation failed")
	errTokenValidationFailed = errors.New("token validation failed")
)

func TestJWTService_GenerateTokens(t *testing.T) {
	Convey("Given a JWTService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenService := mocks.NewMockTokenService(ctrl)
		jwtService := NewJWTService(mockTokenService)

		Convey("When GenerateTokens is called successfully", func() {
			mockTokenService.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)
			mockTokenService.EXPECT().GenerateRefreshToken(testAuthClaims).Return(testRefreshToken, nil)

			accessToken, refreshToken, err := jwtService.GenerateTokens(testAuthClaims)

			Convey("Then the tokens should be generated without error", func() {
				So(err, ShouldBeNil)
				So(accessToken, ShouldEqual, testAccessToken)
				So(refreshToken, ShouldEqual, testRefreshToken)
			})
		})

		Convey("When GenerateTokens fails to generate access token", func() {
			mockTokenService.EXPECT().GenerateAccessToken(testAuthClaims).Return("", errTokenGenerationFailed)

			accessToken, refreshToken, err := jwtService.GenerateTokens(testAuthClaims)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(accessToken, ShouldBeEmpty)
				So(refreshToken, ShouldBeEmpty)
			})
		})

		Convey("When GenerateTokens fails to generate refresh token", func() {
			mockTokenService.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)
			mockTokenService.EXPECT().GenerateRefreshToken(testAuthClaims).Return("", errTokenGenerationFailed)

			accessToken, refreshToken, err := jwtService.GenerateTokens(testAuthClaims)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(accessToken, ShouldBeEmpty)
				So(refreshToken, ShouldBeEmpty)
			})
		})
	})
}

func TestJWTService_ValidateToken(t *testing.T) {
	Convey("Given a JWTService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenService := mocks.NewMockTokenService(ctrl)
		jwtService := NewJWTService(mockTokenService)

		Convey("When ValidateToken is called successfully", func() {
			mockTokenService.EXPECT().ValidateToken(testAccessToken).Return(&testAuthClaims, nil)

			claims, err := jwtService.ValidateToken(testAccessToken)

			Convey("Then the token should be validated without error", func() {
				So(err, ShouldBeNil)
				So(claims, ShouldResemble, &testAuthClaims)
			})
		})

		Convey("When ValidateToken fails", func() {
			mockTokenService.EXPECT().ValidateToken(testAccessToken).Return(nil, errTokenValidationFailed)

			claims, err := jwtService.ValidateToken(testAccessToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenValidationFailed)
				So(claims, ShouldBeNil)
			})
		})
	})
}

func TestJWTService_RefreshAccessToken(t *testing.T) {
	Convey("Given a JWTService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenService := mocks.NewMockTokenService(ctrl)
		jwtService := NewJWTService(mockTokenService)

		Convey("When RefreshAccessToken is called successfully", func() {
			mockTokenService.EXPECT().ValidateToken(testRefreshToken).Return(&testAuthClaims, nil)
			mockTokenService.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)

			newAccessToken, err := jwtService.RefreshAccessToken(testRefreshToken)

			Convey("Then a new access token should be generated without error", func() {
				So(err, ShouldBeNil)
				So(newAccessToken, ShouldEqual, testAccessToken)
			})
		})

		Convey("When RefreshAccessToken fails to validate refresh token", func() {
			mockTokenService.EXPECT().ValidateToken(testRefreshToken).Return(nil, errTokenValidationFailed)

			newAccessToken, err := jwtService.RefreshAccessToken(testRefreshToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenValidationFailed)
				So(newAccessToken, ShouldBeEmpty)
			})
		})

		Convey("When RefreshAccessToken fails to generate new access token", func() {
			mockTokenService.EXPECT().ValidateToken(testRefreshToken).Return(&testAuthClaims, nil)
			mockTokenService.EXPECT().GenerateAccessToken(testAuthClaims).Return("", errTokenGenerationFailed)

			newAccessToken, err := jwtService.RefreshAccessToken(testRefreshToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(newAccessToken, ShouldBeEmpty)
			})
		})
	})
}
