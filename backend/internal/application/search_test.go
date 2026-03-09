package application

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestEscapeLikePattern(t *testing.T) {
	Convey("Given inputs with LIKE characters", t, func() {
		testCases := []struct {
			name     string
			input    string
			expected string
		}{
			{"Empty input", "", ""},
			{"No special characters", "john", "john"},
			{"Escapes percent", "100%", "100\\%"},
			{"Escapes underscore", "john_doe", "john\\_doe"},
			{"Escapes backslash", "path\\to", "path\\\\to"},
			{"Escapes mixed", "john_%\\", "john\\_\\%\\\\"},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := escapeLikePattern(tc.input)
				So(result, ShouldEqual, tc.expected)
			})
		}
	})
}
