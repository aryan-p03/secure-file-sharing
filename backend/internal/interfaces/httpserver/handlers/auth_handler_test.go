package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	validRegisterRequest = dto.RegisterRequest{
		Username:            "testuser",
		Email:               "testuser@example.com",
		Password:            "StrongP@ssw0rd!",
		PublicKey:           "examplePublicKey",
		EncryptedPrivateKey: "exampleEncryptedPrivateKey",
	}

	validLoginRequest = dto.LoginRequest{
		Username: "testuser",
		Password: "StrongP@ssw0rd!",
	}

	now = time.Now()

	exampleUser = &models.User{
		ID:                  uuid.New(),
		Username:            "testuser",
		Email:               "testuser@example.com",
		PasswordHash:        "hashedPassword",
		PublicKey:           "examplePublicKey",
		EncryptedPrivateKey: "exampleEncryptedPrivateKey",
		CreatedAt:           now,
	}

	exampleAccessToken  = "exampleAccessToken"
	exampleRefreshToken = "exampleRefreshToken"
)

func TestAuthHandler_Register(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)
		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		tokenService := application.NewTokenService(mockTokenGenerator)
		userService := application.NewUserService(mockUserRepo, mockHasher, mockLogger)

		handler := NewAuthHandler(userService, tokenService, mockLogger)

		Convey("When a valid register request is made", func() {
			body, err := json.Marshal(validRegisterRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserRepo.EXPECT().CheckUsernameExists(ctx, validRegisterRequest.Username).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, validRegisterRequest.Email).Return(false, nil)
			mockHasher.EXPECT().Hash(validRegisterRequest.Password).Return("hashed-password", nil)
			mockUserRepo.EXPECT().CreateUser(ctx, gomock.AssignableToTypeOf(&models.User{})).Return(nil)
			mockTokenGenerator.EXPECT().GenerateAccessToken(gomock.AssignableToTypeOf(models.AuthClaims{})).Return(exampleAccessToken, nil)
			mockTokenGenerator.EXPECT().GenerateRefreshToken(gomock.AssignableToTypeOf(models.AuthClaims{})).Return(exampleRefreshToken, nil)

			handler.Register(rec, req)

			Convey("Then the response should be successful with tokens set in cookies", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusCreated)

				cookies := res.Cookies()
				var accessTokenCookie, refreshTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == "access_token" {
						accessTokenCookie = cookie
					}
					if cookie.Name == "refresh_token" {
						refreshTokenCookie = cookie
					}
				}

				So(accessTokenCookie, ShouldNotBeNil)
				So(accessTokenCookie.Value, ShouldEqual, exampleAccessToken)

				So(refreshTokenCookie, ShouldNotBeNil)
				So(refreshTokenCookie.Value, ShouldEqual, exampleRefreshToken)
			})
		})

		Convey("When an invalid register request is made with an existing username", func() {
			body, err := json.Marshal(validRegisterRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserRepo.EXPECT().CheckUsernameExists(ctx, validRegisterRequest.Username).Return(true, nil)
			mockLogger.EXPECT().Error("failed to register user", gomock.Any())

			handler.Register(rec, req)

			Convey("Then the response should indicate a bad request due to invalid username", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusConflict)

				expectedResponse := models.NewAPIError(models.CodeConflict, "The username is already taken.", models.NewFieldSource("/username"))

				var apiError models.APIError
				err = json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestAuthHandler_Login(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)
		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		tokenService := application.NewTokenService(mockTokenGenerator)
		userService := application.NewUserService(mockUserRepo, mockHasher, mockLogger)

		handler := NewAuthHandler(userService, tokenService, mockLogger)

		Convey("When a valid login request is made", func() {
			body, err := json.Marshal(validLoginRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserRepo.EXPECT().GetUserByUsername(ctx, validLoginRequest.Username).Return(exampleUser, nil)
			mockHasher.EXPECT().Verify(validLoginRequest.Password, exampleUser.PasswordHash).Return(true, nil)
			mockTokenGenerator.EXPECT().GenerateAccessToken(gomock.AssignableToTypeOf(models.AuthClaims{})).Return(exampleAccessToken, nil)
			mockTokenGenerator.EXPECT().GenerateRefreshToken(gomock.AssignableToTypeOf(models.AuthClaims{})).Return(exampleRefreshToken, nil)

			handler.Login(rec, req)

			Convey("Then the response should be successful with tokens set in cookies", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusOK)

				cookies := res.Cookies()
				var accessTokenCookie, refreshTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == "access_token" {
						accessTokenCookie = cookie
					}
					if cookie.Name == "refresh_token" {
						refreshTokenCookie = cookie
					}
				}

				So(accessTokenCookie, ShouldNotBeNil)
				So(accessTokenCookie.Value, ShouldEqual, exampleAccessToken)

				So(refreshTokenCookie, ShouldNotBeNil)
				So(refreshTokenCookie.Value, ShouldEqual, exampleRefreshToken)
			})
		})

		Convey("When an invalid login request is made with wrong password", func() {
			body, err := json.Marshal(validLoginRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserRepo.EXPECT().GetUserByUsername(ctx, validLoginRequest.Username).Return(exampleUser, nil)
			mockHasher.EXPECT().Verify(validLoginRequest.Password, exampleUser.PasswordHash).Return(false, nil)
			mockLogger.EXPECT().Error("failed to login user", gomock.Any())

			handler.Login(rec, req)

			Convey("Then the response should indicate unauthorized due to wrong credentials", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "The password provided is incorrect.", models.NewFieldSource("/password"))

				var apiError models.APIError
				err = json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}
