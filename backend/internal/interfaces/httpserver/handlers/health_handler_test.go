package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testHealthStatusHealthy = &models.HealthStatus{
		Status: "healthy",
		Details: map[string]string{
			"database":     "healthy",
			"file_storage": "healthy",
		},
	}

	testHealthStatusUnhealthy = &models.HealthStatus{
		Status: "unhealthy",
		Details: map[string]string{
			"database":     "unhealthy",
			"file_storage": "healthy",
		},
	}
)

func TestHealthHandler_Check(t *testing.T) {
	Convey("Given a HealthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockLogger := domainmocks.NewMockLogger(ctrl)
		mockHealthService := applicationmocks.NewMockHealthService(ctrl)
		handler := NewHealthHandler(mockHealthService, mockLogger)

		Convey("When the health check returns healthy status", func() {
			req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockHealthService.EXPECT().Check(ctx).Return(*testHealthStatusHealthy)

			handler.Check(rec, req)
			resp := rec.Result()

			Convey("Then the response should be 200 OK with healthy status", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusOK)

				var healthStatus models.HealthStatus
				err := json.NewDecoder(resp.Body).Decode(&healthStatus)
				So(err, ShouldBeNil)
				So(healthStatus, ShouldResemble, *testHealthStatusHealthy)
			})
		})

		Convey("When the health check returns unhealthy status", func() {
			req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
			rec := httptest.NewRecorder()
			ctx := req.Context()

			mockHealthService.EXPECT().Check(ctx).Return(*testHealthStatusUnhealthy)
			mockLogger.EXPECT().Error("health check failed", gomock.Any())

			handler.Check(rec, req)
			resp := rec.Result()

			Convey("Then the response should be 503 Service Unavailable with unhealthy status", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusServiceUnavailable)

				var healthStatus models.HealthStatus
				err := json.NewDecoder(resp.Body).Decode(&healthStatus)
				So(err, ShouldBeNil)
				So(healthStatus, ShouldResemble, *testHealthStatusUnhealthy)
			})
		})
	})
}
