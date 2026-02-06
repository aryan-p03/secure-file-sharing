package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/cookies"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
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
		PrivateKeySalt:      "examplePrivateKeySalt",
		PrivateKeyIV:        "examplePrivateKeyIV",
	}

	validLoginRequest = dto.LoginRequest{
		Username: "testuser",
		Password: "StrongP@ssw0rd!",
	}

	now         = time.Now()
	exampleUUID = uuid.New()

	exampleUser = &models.User{
		ID:                  exampleUUID,
		Username:            "testuser",
		Email:               "testuser@example.com",
		PasswordHash:        "hashedPassword",
		CreatedAt:           now,
		PublicKey:           "examplePublicKey",
		EncryptedPrivateKey: "exampleEncryptedPrivateKey",
		PrivateKeySalt:      "examplePrivateKeySalt",
		PrivateKeyIV:        "examplePrivateKeyIV",
	}

	exampleClaims = models.AuthClaims{
		UserID:   exampleUUID,
		Username: "testuser",
		Email:    "testuser@example.com",
	}

	exampleAccessToken  = "exampleAccessToken"
	exampleRefreshToken = "exampleRefreshToken"
)

func TestAuthHandler_Register(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockTokenService := applicationmocks.NewMockTokenService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		handler := NewAuthHandler(mockUserService, mockTokenService, mockLogger)

		Convey("When a valid register request is made", func() {
			body, err := json.Marshal(validRegisterRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().RegisterUser(ctx, validRegisterRequest.Username, validRegisterRequest.Email, validRegisterRequest.Password, validRegisterRequest.PublicKey, validRegisterRequest.EncryptedPrivateKey, validRegisterRequest.PrivateKeySalt, validRegisterRequest.PrivateKeyIV).Return(exampleUser, nil)
			mockTokenService.EXPECT().GenerateTokens(exampleClaims).Return(exampleAccessToken, exampleRefreshToken, nil)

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

			Convey("And the response body should contain the registered user's information and crypto keys", func() {
				res := rec.Result()

				expectedResponse := dto.AuthResponse{
					User: dto.MeResponse{
						UserID:   exampleClaims.UserID.String(),
						Username: exampleClaims.Username,
						Email:    exampleClaims.Email,
					},
					Crypto: dto.AuthCryptoResponse{
						PublicKey:           exampleUser.PublicKey,
						EncryptedPrivateKey: exampleUser.EncryptedPrivateKey,
						PrivateKeySalt:      exampleUser.PrivateKeySalt,
						PrivateKeyIV:        exampleUser.PrivateKeyIV,
					},
				}

				var authResponse dto.AuthResponse
				err = json.NewDecoder(res.Body).Decode(&authResponse)
				So(err, ShouldBeNil)
				So(authResponse, ShouldResemble, expectedResponse)
			})
		})

		Convey("When an invalid JSON body is sent", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte("invalid json")))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode register request", gomock.Any())

			handler.Register(rec, req)

			Convey("Then the response should indicate a bad request due to invalid JSON", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The request body is invalid or malformed.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When RegisterUser returns an error", func() {
			body, err := json.Marshal(validRegisterRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().RegisterUser(ctx, validRegisterRequest.Username, validRegisterRequest.Email, validRegisterRequest.Password, validRegisterRequest.PublicKey, validRegisterRequest.EncryptedPrivateKey, validRegisterRequest.PrivateKeySalt, validRegisterRequest.PrivateKeyIV).Return(nil, domainerrors.ErrUsernameAlreadyExists)
			mockLogger.EXPECT().Error("failed to register user", gomock.Any())

			handler.Register(rec, req)

			Convey("Then the response should indicate a conflict due to existing username", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusConflict)

				expectedResponse := models.NewAPIError(models.CodeConflict, "The username is already taken.", models.NewFieldSource("username"))

				var apiError models.APIError
				err = json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GenerateTokens returns an error", func() {
			body, err := json.Marshal(validRegisterRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().RegisterUser(ctx, validRegisterRequest.Username, validRegisterRequest.Email, validRegisterRequest.Password, validRegisterRequest.PublicKey, validRegisterRequest.EncryptedPrivateKey, validRegisterRequest.PrivateKeySalt, validRegisterRequest.PrivateKeyIV).Return(exampleUser, nil)
			mockTokenService.EXPECT().GenerateTokens(exampleClaims).Return("", "", errors.New("token generation failed"))
			mockLogger.EXPECT().Error("failed to generate tokens", gomock.Any())

			handler.Register(rec, req)

			Convey("Then the response should indicate an internal server error due to token generation failure", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := apierrors.NewInternalServerError()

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

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockTokenService := applicationmocks.NewMockTokenService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		handler := NewAuthHandler(mockUserService, mockTokenService, mockLogger)

		Convey("When a valid login request is made", func() {
			body, err := json.Marshal(validLoginRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().LoginUser(ctx, validLoginRequest.Username, validLoginRequest.Password).Return(exampleUser, nil)
			mockTokenService.EXPECT().GenerateTokens(exampleClaims).Return(exampleAccessToken, exampleRefreshToken, nil)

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

			Convey("And the response body should contain the logged in user's information and crypto keys", func() {
				res := rec.Result()

				expectedResponse := dto.AuthResponse{
					User: dto.MeResponse{
						UserID:   exampleClaims.UserID.String(),
						Username: exampleClaims.Username,
						Email:    exampleClaims.Email,
					},
					Crypto: dto.AuthCryptoResponse{
						PublicKey:           exampleUser.PublicKey,
						EncryptedPrivateKey: exampleUser.EncryptedPrivateKey,
						PrivateKeySalt:      exampleUser.PrivateKeySalt,
						PrivateKeyIV:        exampleUser.PrivateKeyIV,
					},
				}

				var authResponse dto.AuthResponse
				err := json.NewDecoder(res.Body).Decode(&authResponse)
				So(err, ShouldBeNil)
				So(authResponse, ShouldResemble, expectedResponse)
			})
		})

		Convey("When an invalid JSON body is sent", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader([]byte("invalid json")))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode login request", gomock.Any())

			handler.Login(rec, req)

			Convey("Then the response should indicate a bad request due to invalid JSON", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The request body is invalid or malformed.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When LoginUser returns an error", func() {
			body, err := json.Marshal(validLoginRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().LoginUser(ctx, validLoginRequest.Username, validLoginRequest.Password).Return(nil, domainerrors.ErrUsernameNotFound)
			mockLogger.EXPECT().Error("failed to login user", gomock.Any())

			handler.Login(rec, req)

			Convey("Then the response should indicate not found due to invalid username", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusNotFound)

				expectedResponse := models.NewAPIError(models.CodeNotFound, "The username does not exist.", models.NewFieldSource("username"))

				var apiError models.APIError
				err = json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GenerateTokens returns an error", func() {
			body, err := json.Marshal(validLoginRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockUserService.EXPECT().LoginUser(ctx, validLoginRequest.Username, validLoginRequest.Password).Return(exampleUser, nil)
			mockTokenService.EXPECT().GenerateTokens(exampleClaims).Return("", "", errors.New("token generation failed"))
			mockLogger.EXPECT().Error("failed to generate tokens", gomock.Any())

			handler.Login(rec, req)

			Convey("Then the response should indicate an internal server error due to token generation failure", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := apierrors.NewInternalServerError()

				var apiError models.APIError
				err = json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestAuthHandler_RefreshAccessToken(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockTokenService := applicationmocks.NewMockTokenService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		handler := NewAuthHandler(mockUserService, mockTokenService, mockLogger)

		Convey("When a valid refresh token request is made", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			req.AddCookie(&http.Cookie{
				Name:  cookies.RefreshTokenCookieName,
				Value: exampleRefreshToken,
			})
			rec := httptest.NewRecorder()

			mockTokenService.EXPECT().RefreshAccessToken(exampleRefreshToken).Return(exampleAccessToken, nil)

			handler.RefreshAccessToken(rec, req)

			Convey("Then the response should be successful with new access token in cookie", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusNoContent)

				cookies := res.Cookies()
				var accessTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == "access_token" {
						accessTokenCookie = cookie
					}
				}

				So(accessTokenCookie, ShouldNotBeNil)
				So(accessTokenCookie.Value, ShouldEqual, exampleAccessToken)
			})
		})

		Convey("When the refresh token cookie is missing", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get refresh token cookie", gomock.Any())

			handler.RefreshAccessToken(rec, req)

			Convey("Then the response should indicate unauthorized due to missing refresh token", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "Authentication is required to access this resource.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When RefreshAccessToken returns an error", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			req.AddCookie(&http.Cookie{
				Name:  cookies.RefreshTokenCookieName,
				Value: exampleRefreshToken,
			})
			rec := httptest.NewRecorder()

			mockTokenService.EXPECT().RefreshAccessToken(exampleRefreshToken).Return("", errors.New("invalid refresh token"))
			mockLogger.EXPECT().Error("failed to refresh access token", gomock.Any())

			handler.RefreshAccessToken(rec, req)

			Convey("Then the response should indicate unauthorized due to invalid refresh token", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "Authentication is required to access this resource.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockTokenService := applicationmocks.NewMockTokenService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		handler := NewAuthHandler(mockUserService, mockTokenService, mockLogger)

		Convey("When a logout request is made", func() {
			req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
			rec := httptest.NewRecorder()

			handler.Logout(rec, req)

			Convey("Then the response should be successful with cookies cleared", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusNoContent)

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
				So(accessTokenCookie.Value, ShouldEqual, "")

				So(refreshTokenCookie, ShouldNotBeNil)
				So(refreshTokenCookie.Value, ShouldEqual, "")
			})
		})
	})
}

func TestAuthHandler_Me(t *testing.T) {
	Convey("Given an AuthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockTokenService := applicationmocks.NewMockTokenService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), &exampleClaims)
		handler := NewAuthHandler(mockUserService, mockTokenService, mockLogger)

		Convey("When a valid Me request is made", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/me", nil)
			rec := httptest.NewRecorder()

			handler.Me(rec, req)

			Convey("Then the response should contain the user's information", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusOK)

				expectedResponse := dto.MeResponse{
					UserID:   exampleClaims.UserID.String(),
					Username: exampleClaims.Username,
					Email:    exampleClaims.Email,
				}

				var meResponse dto.MeResponse
				err := json.NewDecoder(res.Body).Decode(&meResponse)
				So(err, ShouldBeNil)
				So(meResponse, ShouldResemble, expectedResponse)
			})
		})

		Convey("When there are no claims in the context", func() {
			req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.Me(rec, req)

			Convey("Then the response should indicate an error due to missing claims", func() {
				res := rec.Result()

				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "Authentication is required to access this resource.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}
