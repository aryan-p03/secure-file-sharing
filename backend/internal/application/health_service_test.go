package application

import (
	"context"
	"errors"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestHealthService_Check(t *testing.T) {
	Convey("Given a HealthService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := domainmocks.NewMockDB(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)
		healthService := NewHealthService(mockDB, mockFileStorage)

		ctx := context.Background()

		Convey("When the health checks are successful", func() {
			mockDB.EXPECT().Ping(ctx).Return(nil)
			mockFileStorage.EXPECT().HealthCheck(ctx).Return(nil)

			result := healthService.Check(ctx)

			Convey("Then the status should be healthy", func() {
				So(result.Status, ShouldEqual, "healthy")
				So(result.Details["database"], ShouldEqual, "healthy")
				So(result.Details["file_storage"], ShouldEqual, "healthy")
			})
		})

		Convey("When the health checks fail", func() {
			mockDB.EXPECT().Ping(ctx).Return(errors.New("connection failed"))
			mockFileStorage.EXPECT().HealthCheck(ctx).Return(errors.New("connection failed"))

			result := healthService.Check(ctx)

			Convey("Then the status should be unhealthy", func() {
				So(result.Status, ShouldEqual, "unhealthy")
				So(result.Details["database"], ShouldEqual, "connection failed")
				So(result.Details["file_storage"], ShouldEqual, "connection failed")
			})
		})
	})
}
