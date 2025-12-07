package validation

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIsUsernameValid(t *testing.T) {
	Convey("Given various usernames", t, func() {
		testCases := []struct {
			name     string
			username string
			valid    bool
		}{
			{"Valid username", "user_name123", true},
			{"Too short", "ab", false},
			{"Too long", "a_very_long_username_exceeding_thirty_two_chars", false},
			{"Invalid characters", "user!name", false},
			{"Empty username", "", false},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := IsUsernameValid(tc.username)
				So(result, ShouldEqual, tc.valid)
			})
		}
	})
}

func TestIsEmailValid(t *testing.T) {
	Convey("Given various email addresses", t, func() {
		testCases := []struct {
			name  string
			email string
			valid bool
		}{
			{"Valid email", "user@example.com", true},
			{"Missing @", "userexample.com", false},
			{"Missing domain", "user@", false},
			{"Invalid characters", "user!name@example.com", false},
			{"Empty email", "", false},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := IsEmailValid(tc.email)
				So(result, ShouldEqual, tc.valid)
			})
		}
	})
}

func TestIsPasswordValid(t *testing.T) {
	Convey("Given various passwords", t, func() {
		testCases := []struct {
			name     string
			password string
			valid    bool
		}{
			{"Valid password", "StrongP@ssw0rd!", true},
			{"Too short", "short", false},
			{"No uppercase", "nouppercase", false},
			{"No lowercase", "NOLOWERCASE", false},
			{"No digit", "PasswordWith!NoDigits", false},
			{"No special char", "WeakPass1", false},
			{"Empty password", "", false},
		}

		for _, tc := range testCases {
			Convey(tc.name, func() {
				result := IsPasswordValid(tc.password)
				So(result, ShouldEqual, tc.valid)
			})
		}
	})
}
