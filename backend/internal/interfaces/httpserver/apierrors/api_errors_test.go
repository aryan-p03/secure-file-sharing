package apierrors

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetStatusCodeFromAPIErrorCode(t *testing.T) {
	testCases := []struct {
		name           string
		errorCode      models.Code
		expectedStatus int
	}{
		{
			name:           "BadRequest returns 400",
			errorCode:      models.CodeBadRequest,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "NotFound returns 404",
			errorCode:      models.CodeNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Conflict returns 409",
			errorCode:      models.CodeConflict,
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "InternalError returns 500",
			errorCode:      models.CodeInternalError,
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "UnknownError returns 500",
			errorCode:      models.Code("some_unknown_code"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	Convey("getStatusCodeFromAPIErrorCode maps codes correctly", t, func() {
		for _, tc := range testCases {
			Convey(tc.name, func() {
				So(getStatusCodeFromAPIErrorCode(tc.errorCode), ShouldEqual, tc.expectedStatus)
			})
		}
	})
}

func TestWriteAPIErrorResponse(t *testing.T) {
	Convey("Given an APIError", t, func() {
		apiErr := NewInternalServerError()

		Convey("When WriteAPIErrorResponse is called", func() {
			r := httptest.NewRecorder()
			WriteAPIErrorResponse(nil, r, apiErr)

			Convey("Then the response should have the correct status code, headers and body", func() {
				So(r.Code, ShouldEqual, http.StatusInternalServerError)
				So(r.Header().Get("Content-Type"), ShouldEqual, "application/json")

				var respBody models.APIError
				err := json.Unmarshal(r.Body.Bytes(), &respBody)
				So(err, ShouldBeNil)

				So(respBody, ShouldResemble, *apiErr)
			})
		})
	})
}
