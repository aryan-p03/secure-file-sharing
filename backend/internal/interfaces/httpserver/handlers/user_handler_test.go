package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testUserSearchResponse = []*dto.UserSearchResponse{
		{
			UserID:   testUserID.String(),
			Username: testUsername,
			Email:    testEmail,
		},
	}

	testPublicKey = "test-public-key"

	testUserPublicKeyResponse = &dto.UserPublicKeyResponse{
		UserID:    testUserID.String(),
		PublicKey: testPublicKey,
	}
)

func TestUserHandler_GetUsers(t *testing.T) {
	Convey("Given a UserHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewUserHandler(mockUserService, mockLogger)

		Convey("When GetUsers is called with valid parameters", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users?search=abc", nil)
			rec := httptest.NewRecorder()

			mockUserService.EXPECT().GetUsers(ctx, testClaims.UserID.String(), "abc", 20, 0).
				Return(testUserSearchResponse, 1, nil)

			handler.GetUsers(rec, req)
			res := rec.Result()

			Convey("Then it should return a successful response with the user list", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var userSearchListResponse dto.UserSearchListResponse
				err := json.NewDecoder(res.Body).Decode(&userSearchListResponse)
				So(err, ShouldBeNil)

				expectedResponse := &dto.UserSearchListResponse{
					Items: testUserSearchResponse,
					Pagination: &dto.PaginationResponse{
						Page:            1,
						PageSize:        20,
						TotalItems:      1,
						TotalPages:      1,
						HasNextPage:     false,
						HasPreviousPage: false,
					},
				}

				So(userSearchListResponse, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetUsers is called without claims in context", func() {
			req := httptest.NewRequest(http.MethodGet, "/users?search=abc", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetUsers(rec, req)
			res := rec.Result()

			Convey("Then the response status should be 401 Unauthorized with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "Authentication is required to access this resource.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetUsers is called with invalid pagination parameters", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users?search=abc&page=invalid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid pagination parameters", gomock.Any())

			handler.GetUsers(rec, req)
			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The 'page' parameter must be a positive integer.", models.NewParamSource("page"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetUsers is called and the userService.GetUsers returns an error", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users?search=abc", nil)
			rec := httptest.NewRecorder()

			mockUserService.EXPECT().GetUsers(ctx, testClaims.UserID.String(), "abc", 20, 0).
				Return(nil, 0, errors.New("database error"))

			mockLogger.EXPECT().Error("failed to retrieve users", gomock.Any())

			handler.GetUsers(rec, req)
			res := rec.Result()

			Convey("Then the response status should be 500 Internal Server Error", func() {
				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := apierrors.NewInternalServerError()

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestUserHandler_GetUserPublicKey(t *testing.T) {
	Convey("Given a UserHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUserService := applicationmocks.NewMockUserService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		handler := NewUserHandler(mockUserService, mockLogger)

		Convey("When GetUserPublicKey is called with a valid user ID", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("userId", testUserID.String())
			ctx := context.WithValue(context.Background(), chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users/"+testUserID.String()+"/public-key", nil)
			rec := httptest.NewRecorder()

			mockUserService.EXPECT().GetUserPublicKey(ctx, testUserID.String()).
				Return(testUserPublicKeyResponse, nil)

			handler.GetUserPublicKey(rec, req)
			res := rec.Result()

			Convey("Then it should return a successful response with the user's public key", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var userPublicKeyResponse dto.UserPublicKeyResponse
				err := json.NewDecoder(res.Body).Decode(&userPublicKeyResponse)
				So(err, ShouldBeNil)

				So(userPublicKeyResponse, ShouldResemble, *testUserPublicKeyResponse)
			})
		})

		Convey("When GetUserPublicKey is called with an invalid user ID", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("userId", "invalid-uuid")
			ctx := context.WithValue(context.Background(), chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users/invalid-uuid/public-key", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid user id", gomock.Any())

			handler.GetUserPublicKey(rec, req)
			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided user ID is not valid.", models.NewParamSource("userId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetUserPublicKey is called and the userService.GetUserPublicKey returns an error", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("userId", testUserID.String())
			ctx := context.WithValue(context.Background(), chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/users/"+testUserID.String()+"/public-key", nil)
			rec := httptest.NewRecorder()

			mockUserService.EXPECT().GetUserPublicKey(ctx, testUserID.String()).
				Return(nil, errors.New("database error"))

			mockLogger.EXPECT().Error("failed to get user public key", gomock.Any())

			handler.GetUserPublicKey(rec, req)
			res := rec.Result()

			Convey("Then the response status should be 500 Internal Server Error", func() {
				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := apierrors.NewInternalServerError()

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}
