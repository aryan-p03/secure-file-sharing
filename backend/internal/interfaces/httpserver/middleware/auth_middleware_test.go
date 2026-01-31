package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/cookies"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	validtoken = "validToken"

	validClaims = &models.AuthClaims{
		UserID:    uuid.New(),
		Username:  "testuser",
		Email:     "testemail@example.com",
		TokenType: models.AccessToken,
	}
)

// These tests also indirectly test the extractAccessToken function
func TestRequireAuth(t *testing.T) {
	Convey("Given a mocked logger, tokenGenerator and NextHandler", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockLogger := domainmocks.NewMockLogger(ctrl)
		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)

		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := GetClaimsFromContext(r.Context())
			So(err, ShouldBeNil)
			So(claims, ShouldResemble, validClaims)
			w.WriteHeader(http.StatusOK)
		})

		middleware := RequireAuth(mockLogger, mockTokenGenerator)

		Convey("When a request with only a valid authorization header is processed", func() {
			mockTokenGenerator.EXPECT().ValidateAccessToken(validtoken).Return(validClaims, nil)

			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.Header.Set(authorizationHeader, bearerPrefix+validtoken)

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should proceed to the next handler", func() {
				So(rr.Code, ShouldEqual, http.StatusOK)
			})
		})

		Convey("When a request with only a valid access_token cookie is processed", func() {
			mockTokenGenerator.EXPECT().ValidateAccessToken(validtoken).Return(validClaims, nil)

			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.AddCookie(&http.Cookie{
				Name:  cookies.AccessTokenCookieName,
				Value: validtoken,
			})

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should proceed to the next handler", func() {
				So(rr.Code, ShouldEqual, http.StatusOK)
			})
		})

		Convey("When a request with a missing authorization header and cookie is processed", func() {
			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should be rejected with Unauthorized status", func() {
				So(rr.Code, ShouldEqual, http.StatusUnauthorized)
			})
		})

		Convey("When a request with a missing Bearer prefix in the authorization header is processed", func() {
			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.Header.Set(authorizationHeader, validtoken)

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should be rejected with Unauthorized status", func() {
				So(rr.Code, ShouldEqual, http.StatusUnauthorized)
			})
		})

		Convey("When a request with an invalid token is processed", func() {
			mockTokenGenerator.EXPECT().ValidateAccessToken("invalidToken").Return(nil, errors.New("invalid token"))

			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.Header.Set(authorizationHeader, bearerPrefix+"invalidToken")

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should be rejected with Unauthorized status", func() {
				So(rr.Code, ShouldEqual, http.StatusUnauthorized)
			})
		})
	})
}

// This test covers both ContextWithClaims and GetClaimsFromContext functions
func TestGetClaimsFromContext(t *testing.T) {
	Convey("Given a context with valid AuthClaims", t, func() {
		ctx := ContextWithClaims(context.Background(), validClaims)

		Convey("When retrieving claims from the context", func() {
			claims, err := GetClaimsFromContext(ctx)

			Convey("Then the correct claims should be returned without error", func() {
				So(err, ShouldBeNil)
				So(claims, ShouldResemble, validClaims)
			})
		})
	})

	Convey("Given a context without AuthClaims", t, func() {
		ctx := context.Background()

		Convey("When retrieving claims from the context", func() {
			claims, err := GetClaimsFromContext(ctx)

			Convey("Then an error should be returned indicating unauthorized access", func() {
				So(err, ShouldEqual, domainerrors.ErrUnauthorized)
				So(claims, ShouldBeNil)
			})
		})
	})
}
