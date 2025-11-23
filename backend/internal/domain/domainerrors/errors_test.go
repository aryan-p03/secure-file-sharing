package domainerrors

import (
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetErrorDescription(t *testing.T) {
	Convey("Given a known domain error", t, func() {
		err := ErrUsernameAlreadyExists

		Convey("When GetErrorDescription is called", func() {
			description := GetErrorDescription(err)

			Convey("Then the correct description should be returned", func() {
				So(description, ShouldEqual, "The username is already taken.")
			})
		})
	})

	Convey("Given an unknown error", t, func() {
		err := errors.New("some unknown error")

		Convey("When GetErrorDescription is called", func() {
			description := GetErrorDescription(err)

			Convey("Then a generic unknown error message should be returned", func() {
				So(description, ShouldEqual, "An unknown error occurred.")
			})
		})
	})
}
