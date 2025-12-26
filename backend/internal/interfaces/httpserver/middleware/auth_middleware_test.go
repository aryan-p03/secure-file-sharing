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
	validAccessToken = "validAccessToken"
	validUserID      = uuid.New()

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

		Convey("When a request with a valid access token is processed", func() {
			mockTokenGenerator.EXPECT().ValidateToken(validAccessToken).Return(validClaims, nil)

			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.AddCookie(&http.Cookie{Name: "access_token", Value: validAccessToken})

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then the request should proceed to the next handler", func() {
				So(rr.Code, ShouldEqual, http.StatusOK)
			})
		})

		Convey("When a request without an access token is processed", func() {
			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then an unauthorized error should be returned", func() {
				So(rr.Code, ShouldEqual, http.StatusUnauthorized)
			})
		})

		Convey("When a request with an invalid access token is processed", func() {
			invalidAccessToken := "invalidAccessToken"
			mockTokenGenerator.EXPECT().ValidateToken(invalidAccessToken).Return(nil, errors.New("failed validation"))

			req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
			So(err, ShouldBeNil)
			req.AddCookie(&http.Cookie{Name: "access_token", Value: invalidAccessToken})

			rr := httptest.NewRecorder()
			middleware(nextHandler).ServeHTTP(rr, req)

			Convey("Then an unauthorized error should be returned", func() {
				So(rr.Code, ShouldEqual, http.StatusUnauthorized)
			})
		})
	})
}
