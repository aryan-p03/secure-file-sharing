package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	validtoken  = "validToken"
	validUserID = uuid.New()

	validClaims = &models.AuthClaims{
		UserID: validUserID,
	}
)

func TestRequireAuth(t *testing.T) {
	Convey("Given a mocked logger, tokenGenerator and NextHandler", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockLogger := domainmocks.NewMockLogger(ctrl)
		mockTokenGenerator := domainmocks.NewMockTokenGenerator(ctrl)

		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserIDFromContext(r.Context())
			So(userID, ShouldEqual, validUserID)
			w.WriteHeader(http.StatusOK)
		})

		middleware := RequireAuth(mockLogger, mockTokenGenerator)

		Convey("When a request with a valid authorization header is processed", func() {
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

		Convey("When a request with a missing authorization header is processed", func() {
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
