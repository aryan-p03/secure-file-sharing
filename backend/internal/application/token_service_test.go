package application

import (
	"errors"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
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

func TestTokenService_GenerateTokens(t *testing.T) {
	Convey("Given a TokenService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)
		tokenService := NewTokenService(mockTokenGenerator)

		Convey("When GenerateTokens is called successfully", func() {
			mockTokenGenerator.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)
			mockTokenGenerator.EXPECT().GenerateRefreshToken(testAuthClaims).Return(testRefreshToken, nil)

			accessToken, refreshToken, err := tokenService.GenerateTokens(testAuthClaims)

			Convey("Then the tokens should be generated without error", func() {
				So(err, ShouldBeNil)
				So(accessToken, ShouldEqual, testAccessToken)
				So(refreshToken, ShouldEqual, testRefreshToken)
			})
		})

		Convey("When GenerateTokens fails to generate access token", func() {
			mockTokenGenerator.EXPECT().GenerateAccessToken(testAuthClaims).Return("", errTokenGenerationFailed)

			accessToken, refreshToken, err := tokenService.GenerateTokens(testAuthClaims)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(accessToken, ShouldBeEmpty)
				So(refreshToken, ShouldBeEmpty)
			})
		})

		Convey("When GenerateTokens fails to generate refresh token", func() {
			mockTokenGenerator.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)
			mockTokenGenerator.EXPECT().GenerateRefreshToken(testAuthClaims).Return("", errTokenGenerationFailed)

			accessToken, refreshToken, err := tokenService.GenerateTokens(testAuthClaims)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(accessToken, ShouldBeEmpty)
				So(refreshToken, ShouldBeEmpty)
			})
		})
	})
}

func TestTokenService_ValidateToken(t *testing.T) {
	Convey("Given a TokenService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)
		tokenService := NewTokenService(mockTokenGenerator)

		Convey("When ValidateToken is called successfully", func() {
			mockTokenGenerator.EXPECT().ValidateToken(testAccessToken).Return(&testAuthClaims, nil)
			claims, err := tokenService.ValidateToken(testAccessToken)

			Convey("Then the token should be validated without error", func() {
				So(err, ShouldBeNil)
				So(claims, ShouldResemble, &testAuthClaims)
			})
		})

		Convey("When ValidateToken fails", func() {
			mockTokenGenerator.EXPECT().ValidateToken(testAccessToken).Return(nil, errTokenValidationFailed)

			claims, err := tokenService.ValidateToken(testAccessToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenValidationFailed)
				So(claims, ShouldBeNil)
			})
		})
	})
}

func TestTokenService_RefreshAccessToken(t *testing.T) {
	Convey("Given a TokenService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)
		tokenService := NewTokenService(mockTokenGenerator)

		Convey("When RefreshAccessToken is called successfully", func() {
			mockTokenGenerator.EXPECT().ValidateToken(testRefreshToken).Return(&testAuthClaims, nil)
			mockTokenGenerator.EXPECT().GenerateAccessToken(testAuthClaims).Return(testAccessToken, nil)

			newAccessToken, err := tokenService.RefreshAccessToken(testRefreshToken)

			Convey("Then a new access token should be generated without error", func() {
				So(err, ShouldBeNil)
				So(newAccessToken, ShouldEqual, testAccessToken)
			})
		})

		Convey("When RefreshAccessToken fails to validate refresh token", func() {
			mockTokenGenerator.EXPECT().ValidateToken(testRefreshToken).Return(nil, errTokenValidationFailed)

			newAccessToken, err := tokenService.RefreshAccessToken(testRefreshToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenValidationFailed)
				So(newAccessToken, ShouldBeEmpty)
			})
		})

		Convey("When RefreshAccessToken fails to generate new access token", func() {
			mockTokenGenerator.EXPECT().ValidateToken(testRefreshToken).Return(&testAuthClaims, nil)
			mockTokenGenerator.EXPECT().GenerateAccessToken(testAuthClaims).Return("", errTokenGenerationFailed)

			newAccessToken, err := tokenService.RefreshAccessToken(testRefreshToken)

			Convey("Then an error should be returned", func() {
				So(err, ShouldEqual, errTokenGenerationFailed)
				So(newAccessToken, ShouldBeEmpty)
			})
		})
	})
}
