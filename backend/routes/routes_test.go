package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSetupRouter(t *testing.T) {
	Convey("Given a router from SetupRouter", t, func() {
		router := SetupRouter()

		Convey("When a GET request is made to /health", func() {
			req, err := http.NewRequest("GET", "/health", http.NoBody)
			So(err, ShouldBeNil)

			r := httptest.NewRecorder()
			router.ServeHTTP(r, req)

			Convey("Then the response should be 200 OK", func() {
				So(r.Code, ShouldEqual, http.StatusOK)
			})
		})
	})
}
