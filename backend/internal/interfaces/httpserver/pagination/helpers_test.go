package pagination

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestTotalPages(t *testing.T) {
	Convey("Testing TotalPages function", t, func() {
		testCases := []struct {
			name       string
			totalItems int
			pageSize   int
			expected   int
		}{
			{"Zero items", 0, 10, 1},
			{"Exact division", 100, 10, 10},
			{"Non-exact division", 95, 10, 10},
			{"Page size larger than total items", 5, 10, 1},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := TotalPages(tc.totalItems, tc.pageSize)
				So(result, ShouldEqual, tc.expected)
			})
		}
	})
}

func TestHasNextPage(t *testing.T) {
	Convey("Testing HasNextPage function", t, func() {
		testCases := []struct {
			name        string
			currentPage int
			totalPages  int
			expected    bool
		}{
			{"Has next page", 1, 3, true},
			{"No next page", 3, 3, false},
			{"Last page", 5, 5, false},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := HasNextPage(tc.currentPage, tc.totalPages)
				So(result, ShouldEqual, tc.expected)
			})
		}
	})
}

func TestHasPreviousPage(t *testing.T) {
	Convey("Testing HasPreviousPage function", t, func() {
		testCases := []struct {
			name        string
			currentPage int
			expected    bool
		}{
			{"Has previous page", 2, true},
			{"No previous page", 1, false},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := HasPreviousPage(tc.currentPage)
				So(result, ShouldEqual, tc.expected)
			})
		}
	})
}
