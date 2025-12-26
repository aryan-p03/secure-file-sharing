package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"strconv"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestHealthHandler_Check(t *testing.T) {
	Convey("Given a HealthHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := domainmocks.NewMockDB(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)
		service := application.NewHealthService(mockDB, mockFileStorage)
		handler := NewHealthHandler(service, mockLogger)

		tests := []struct {
			name                  string
			dbError               error
			fileStorageError      error
			expectedStatusCode    int
			expectedHealthStatus  string
			expectedHealthDetails map[string]string
			expectedErrorLog      string
		}{
			{
				name:                  "the service is healthy",
				dbError:               nil,
				fileStorageError:      nil,
				expectedStatusCode:    http.StatusOK,
				expectedHealthStatus:  "healthy",
				expectedHealthDetails: map[string]string{"database": "healthy", "file_storage": "healthy"},
				expectedErrorLog:      "",
			},
			{
				name:                  "the service is unhealthy",
				dbError:               errors.New("database connection failed"),
				fileStorageError:      errors.New("file storage connection failed"),
				expectedStatusCode:    http.StatusServiceUnavailable,
				expectedHealthStatus:  "unhealthy",
				expectedHealthDetails: map[string]string{"database": "database connection failed", "file_storage": "file storage connection failed"},
				expectedErrorLog:      "health check failed",
			},
		}

		for _, tc := range tests {
			Convey("When "+tc.name, func() {
				req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
				rec := httptest.NewRecorder()
				ctx := req.Context()

				mockDB.EXPECT().Ping(ctx).Return(tc.dbError)
				mockFileStorage.EXPECT().HealthCheck(ctx).Return(tc.fileStorageError)

				if tc.expectedErrorLog != "" {
					mockLogger.EXPECT().Error(
						gomock.Eq(tc.expectedErrorLog),
						gomock.Any(),
					)
				}

				handler.Check(rec, req)

				Convey("Then the status code should be "+strconv.Itoa(tc.expectedStatusCode), func() {
					So(rec.Code, ShouldEqual, tc.expectedStatusCode)

					Convey("And the Content-Type should be application/json", func() {
						So(rec.Header().Get("Content-Type"), ShouldEqual, "application/json")
					})

					Convey("And the response body should contain the correct health status", func() {
						var resp models.HealthStatus
						err := json.Unmarshal(rec.Body.Bytes(), &resp)
						So(err, ShouldBeNil)
						So(resp.Status, ShouldEqual, tc.expectedHealthStatus)
						So(resp.Details, ShouldResemble, tc.expectedHealthDetails)
					})
				})
			})
		}
	})
}
