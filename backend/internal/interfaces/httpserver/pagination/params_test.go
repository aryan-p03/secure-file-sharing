package pagination

import (
	"context"
	"net/http"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"testing"

	"github.com/go-chi/chi/v5"
	. "github.com/smartystreets/goconvey/convey"
)

func TestGetParamsFromRequest(t *testing.T) {
	testCases := []struct {
		name          string
		pageParam     string
		pageSizeParam string
		expected      *Params
		expectedError error
	}{
		{
			name:          "Valid parameters",
			pageParam:     "2",
			pageSizeParam: "50",
			expected:      &Params{Page: 2, PageSize: 50},
			expectedError: nil,
		},
		{
			name:          "No parameters (defaults)",
			pageParam:     "",
			pageSizeParam: "",
			expected:      &Params{Page: DefaultPage, PageSize: DefaultPageSize},
			expectedError: nil,
		},
		{
			name:          "Invalid page parameter (non-integer)",
			pageParam:     "abc",
			pageSizeParam: "20",
			expected:      nil,
			expectedError: domainerrors.ErrInvalidPageParam,
		},
		{
			name:          "Invalid page parameter (negative)",
			pageParam:     "-1",
			pageSizeParam: "20",
			expected:      nil,
			expectedError: domainerrors.ErrInvalidPageParam,
		},
		{
			name:          "Invalid page size parameter (non-integer)",
			pageParam:     "1",
			pageSizeParam: "xyz",
			expected:      nil,
			expectedError: domainerrors.ErrInvalidPageSizeParam,
		},
		{
			name:          "Invalid page size parameter (negative)",
			pageParam:     "1",
			pageSizeParam: "-10",
			expected:      nil,
			expectedError: domainerrors.ErrInvalidPageSizeParam,
		},
		{
			name:          "Invalid page size parameter (exceeds max)",
			pageParam:     "1",
			pageSizeParam: "200",
			expected:      nil,
			expectedError: domainerrors.ErrInvalidPageSizeParam,
		},
	}

	Convey("Testing GetParamsFromRequest", t, func() {
		for _, tc := range testCases {
			Convey(tc.name, func() {
				req := createRequestWithParams(tc.pageParam, tc.pageSizeParam)
				params, err := GetParamsFromRequest(req)

				So(err, ShouldEqual, tc.expectedError)
				So(params, ShouldResemble, tc.expected)
			})
		}
	})
}

// Helper function to create an HTTP request with specified URL parameters
func createRequestWithParams(pageParam, pageSizeParam string) *http.Request {
	req, _ := http.NewRequest("GET", "/files", nil)
	routerCtx := chi.NewRouteContext()

	if pageParam != "" {
		routerCtx.URLParams.Add(pageParamName, pageParam)
	}
	if pageSizeParam != "" {
		routerCtx.URLParams.Add(pageSizeParamName, pageSizeParam)
	}

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routerCtx))
}
