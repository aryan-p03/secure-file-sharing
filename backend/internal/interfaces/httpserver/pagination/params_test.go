package pagination

import (
	"net/http"
	"net/url"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"testing"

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

// test helper to create HTTP requests with query parameters
func createRequestWithParams(pageParam, pageSizeParam string) *http.Request {
	req, _ := http.NewRequest("GET", "/files", nil)
	queryParams := url.Values{}

	if pageParam != "" {
		queryParams.Add(pageParamName, pageParam)
	}
	if pageSizeParam != "" {
		queryParams.Add(pageSizeParamName, pageSizeParam)
	}

	req.URL.RawQuery = queryParams.Encode()

	return req
}

func TestGetPaginationResponse(t *testing.T) {
	Convey("Given pagination params and a total count", t, func() {
		params := &Params{Page: 2, PageSize: 25}
		totalCount := 60

		Convey("When GetPaginationResponse is called", func() {
			paginationResponse := GetPaginationResponse(params, totalCount)

			Convey("Then the pagination response should be correct", func() {
				So(paginationResponse.Page, ShouldEqual, 2)
				So(paginationResponse.PageSize, ShouldEqual, 25)
				So(paginationResponse.TotalItems, ShouldEqual, 60)
				So(paginationResponse.TotalPages, ShouldEqual, 3)
				So(paginationResponse.HasNextPage, ShouldBeTrue)
				So(paginationResponse.HasPreviousPage, ShouldBeTrue)
			})
		})
	})
}

func TestParams_Offset(t *testing.T) {
	testCases := []struct {
		name     string
		params   *Params
		expected int
	}{
		{
			name:     "Page 1, PageSize 10",
			params:   &Params{Page: 1, PageSize: 10},
			expected: 0,
		},
		{
			name:     "Page 2, PageSize 10",
			params:   &Params{Page: 2, PageSize: 10},
			expected: 10,
		},
		{
			name:     "Page 3, PageSize 25",
			params:   &Params{Page: 3, PageSize: 25},
			expected: 50,
		},
		{
			name:     "Page 5, PageSize 50",
			params:   &Params{Page: 5, PageSize: 50},
			expected: 200,
		},
	}

	Convey("Testing Params.Offset", t, func() {
		for _, tc := range testCases {
			Convey(tc.name, func() {
				offset := tc.params.Offset()
				So(offset, ShouldEqual, tc.expected)
			})
		}
	})
}
