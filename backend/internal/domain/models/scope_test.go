package models

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFileScope_IsValid(t *testing.T) {
	testCases := []struct {
		name     string
		scope    Scope
		expected bool
	}{
		{"ValidOwned", ScopeOwned, true},
		{"ValidSharedWithMe", ScopeSharedWithMe, true},
		{"ValidDeleted", ScopeDeleted, true},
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
		scope    Scope
		expected string
	}{
		{"Owned", ScopeOwned, "owned"},
		{"SharedWithMe", ScopeSharedWithMe, "shared_with_me"},
		{"Deleted", ScopeDeleted, "deleted"},
	}

	for _, tc := range testCases {
		Convey(tc.name, t, func() {
			result := tc.scope.String()
			So(result, ShouldEqual, tc.expected)
		})
	}
}
