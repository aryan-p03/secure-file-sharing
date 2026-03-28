package httpserver

import (
	"testing"

	"github.com/go-chi/chi/v5"
	. "github.com/smartystreets/goconvey/convey"
)

func TestSetupRouter(t *testing.T) {
	Convey("Given a router from SetupRouter", t, func() {
		router := SetupRouter(nil, nil, nil, nil, nil, nil, nil)
		routerCtx := chi.NewRouteContext()

		Convey("Then the following routes should be defined", func() {
			So(router, ShouldNotBeNil)

			expectedRoutes := []struct {
				method string
				path   string
			}{
				{"GET", "/health"},
				{"POST", "/api/v1/auth/register"},
				{"POST", "/api/v1/auth/login"},
				{"POST", "/api/v1/auth/refresh"},
				{"POST", "/api/v1/auth/logout"},
				{"GET", "/api/v1/auth/me"},
				{"GET", "/api/v1/users"},
				{"GET", "/api/v1/users/{userId}/public-key"},
				{"GET", "/api/v1/files"},
				{"POST", "/api/v1/files"},
				{"GET", "/api/v1/files/{fileId}"},
				{"DELETE", "/api/v1/files/{fileId}"},
				{"PATCH", "/api/v1/files/{fileId}"},
				{"GET", "/api/v1/files/{fileId}/content"},
				{"POST", "/api/v1/files/{fileId}/restore"},
				{"GET", "/api/v1/files/{fileId}/shares"},
				{"POST", "/api/v1/files/{fileId}/shares"},
				{"DELETE", "/api/v1/files/{fileId}/shares/{recipientUserId}"},
				{"GET", "/api/v1/folders"},
				{"POST", "/api/v1/folders"},
				{"GET", "/api/v1/folders/{folderId}"},
				{"PATCH", "/api/v1/folders/{folderId}"},
			}

			for _, route := range expectedRoutes {
				So(router.Find(routerCtx, route.method, route.path), ShouldEqual, route.path)
			}
		})
	})
}
