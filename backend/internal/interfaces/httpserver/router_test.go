package httpserver

import (
	"testing"

	"github.com/go-chi/chi/v5"
	. "github.com/smartystreets/goconvey/convey"
)

func TestSetupRouter(t *testing.T) {
	Convey("Given a router from SetupRouter", t, func() {
		router := SetupRouter(nil, nil, nil, nil, nil)
		routerCtx := chi.NewRouteContext()

		Convey("Then the following routes should be defined", func() {
			So(router, ShouldNotBeNil)

			expectedRoutes := []struct {
				method string
				path   string
			}{
				{"GET", "/health"},
				{"POST", "/auth/register"},
				{"POST", "/auth/login"},
				{"POST", "/auth/refresh"},
				{"GET", "/files"},
				{"POST", "/files"},
				{"GET", "/files/{fileId}"},
				{"GET", "/files/{fileId}/content"},
				{"POST", "/files/{fileId}/shares"},
			}

			for _, route := range expectedRoutes {
				So(router.Find(routerCtx, route.method, route.path), ShouldEqual, route.path)
			}
		})
	})
}
