package models

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFileScope_IsValid(t *testing.T) {
	testCases := []struct {
		name     string
		scope    FileScope
		expected bool
	}{
		{"ValidOwned", FileScopeOwned, true},
		{"ValidSharedWithMe", FileScopeSharedWithMe, true},
		{"InvalidEmpty", "", false},
		{"InvalidRandomString", "random", false},
	}

	for _, tc := range testCases {
		Convey(tc.name, t, func() {
			result := tc.scope.IsValid()
			So(result, ShouldEqual, tc.expected)
		})
	}
}

func TestFileScope_String(t *testing.T) {
	testCases := []struct {
		name     string
		scope    FileScope
		expected string
	}{
		{"Owned", FileScopeOwned, "owned"},
		{"SharedWithMe", FileScopeSharedWithMe, "shared_with_me"},
	}

	for _, tc := range testCases {
		Convey(tc.name, t, func() {
			result := tc.scope.String()
			So(result, ShouldEqual, tc.expected)
		})
	}
}
