package cookies

import (
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

var (
	testAccessToken  = "test_access_token"
	testRefreshToken = "test_refresh_token"
)

// This test covers SetAccessTokenCookie, SetRefreshTokenCookie,
// ClearAccessTokenCookie, and ClearRefreshTokenCookie functions.
func TestSetAndClearCookies(t *testing.T) {
	Convey("Given an http.ResponseWriter", t, func() {
		w := httptest.NewRecorder()

		Convey("When SetAccessTokenCookie is called", func() {
			SetAccessTokenCookie(w, testAccessToken)

			Convey("Then the access token cookie should be set correctly", func() {
				cookies := w.Result().Cookies()
				var accessTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == AccessTokenCookieName {
						accessTokenCookie = cookie
						break
					}
				}
				So(accessTokenCookie, ShouldNotBeNil)
				So(accessTokenCookie.Value, ShouldEqual, testAccessToken)
				So(accessTokenCookie.HttpOnly, ShouldBeTrue)
			})
		})

		Convey("When SetRefreshTokenCookie is called", func() {
			SetRefreshTokenCookie(w, testRefreshToken)

			Convey("Then the refresh token cookie should be set correctly", func() {
				cookies := w.Result().Cookies()
				var refreshTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == RefreshTokenCookieName {
						refreshTokenCookie = cookie
						break
					}
				}
				So(refreshTokenCookie, ShouldNotBeNil)
				So(refreshTokenCookie.Value, ShouldEqual, testRefreshToken)
				So(refreshTokenCookie.HttpOnly, ShouldBeTrue)
			})
		})

		Convey("When ClearAccessTokenCookie is called", func() {
			ClearAccessTokenCookie(w)

			Convey("Then the access token cookie should be cleared correctly", func() {
				cookies := w.Result().Cookies()
				var accessTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == AccessTokenCookieName {
						accessTokenCookie = cookie
						break
					}
				}
				So(accessTokenCookie, ShouldNotBeNil)
				So(accessTokenCookie.Value, ShouldEqual, "")
				So(accessTokenCookie.HttpOnly, ShouldBeTrue)
				So(accessTokenCookie.MaxAge, ShouldEqual, -1)
			})
		})

		Convey("When ClearRefreshTokenCookie is called", func() {
			ClearRefreshTokenCookie(w)

			Convey("Then the refresh token cookie should be cleared correctly", func() {
				cookies := w.Result().Cookies()
				var refreshTokenCookie *http.Cookie
				for _, cookie := range cookies {
					if cookie.Name == RefreshTokenCookieName {
						refreshTokenCookie = cookie
						break
					}
				}
				So(refreshTokenCookie, ShouldNotBeNil)
				So(refreshTokenCookie.Value, ShouldEqual, "")
				So(refreshTokenCookie.HttpOnly, ShouldBeTrue)
				So(refreshTokenCookie.MaxAge, ShouldEqual, -1)
			})
		})
	})
}
