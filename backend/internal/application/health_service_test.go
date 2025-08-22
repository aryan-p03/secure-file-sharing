package application

import (
	"context"
	"errors"
	"testing"

	"secure-file-sharing/backend/internal/mocks"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestHealthService_Check(t *testing.T) {
	Convey("Given a HealthService with a mocked DB", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mocks.NewMockDB(ctrl)
		healthService := NewHealthService(mockDB)

		Convey("When the DB ping is successful", func() {
			mockDB.EXPECT().Ping(gomock.Any()).Return(nil)

			result := healthService.Check(context.Background())

			Convey("Then the status should be healthy", func() {
				So(result.Status, ShouldEqual, "healthy")
				So(result.Details["database"], ShouldEqual, "healthy")
			})
		})

		Convey("When the DB ping fails", func() {
			mockDB.EXPECT().Ping(gomock.Any()).Return(errors.New("connection failed"))

			result := healthService.Check(context.Background())

			Convey("Then the status should be unhealthy", func() {
				So(result.Status, ShouldEqual, "unhealthy")
				So(result.Details["database"], ShouldEqual, "connection failed")
			})
		})
	})
}
