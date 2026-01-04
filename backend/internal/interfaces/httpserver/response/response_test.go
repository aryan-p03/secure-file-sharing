package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestWriteJSONResponse(t *testing.T) {
	Convey("Given a ResponseWriter and mockLogger", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockLogger := domainmocks.NewMockLogger(ctrl)

		Convey("When WriteJSONResponse is called with valid parameters", func() {
			w := httptest.NewRecorder()
			statusCode := http.StatusOK
			body := map[string]string{"message": "success"}

			WriteJSONResponse(w, statusCode, body, mockLogger)

			Convey("Then the response should have the correct status code and body", func() {
				resp := w.Result()
				So(resp.StatusCode, ShouldEqual, statusCode)

				var respBody map[string]string
				err := json.NewDecoder(resp.Body).Decode(&respBody)
				So(err, ShouldBeNil)
				So(respBody, ShouldResemble, body)
			})

			Convey("And the Content-Type header should be application/json", func() {
				resp := w.Result()
				So(resp.Header.Get("Content-Type"), ShouldEqual, "application/json")
			})
		})

		Convey("When WriteJSONResponse fails to encode the body", func() {
			w := httptest.NewRecorder()
			statusCode := http.StatusOK

			// Create a body that cannot be JSON encoded (channel type)
			body := make(chan int)

			mockLogger.EXPECT().Error("failed to write JSON response", gomock.Any())

			WriteJSONResponse(w, statusCode, body, mockLogger)

			Convey("Then the response should have the correct status code", func() {
				resp := w.Result()
				So(resp.StatusCode, ShouldEqual, statusCode)
			})
		})
	})
}

func TestWriteErrorResponse(t *testing.T) {
	Convey("Given a domain error", t, func() {
		domainErr := domainerrors.ErrUsernameAlreadyExists

		Convey("When WriteErrorResponse is called", func() {
			r := httptest.NewRecorder()
			WriteErrorResponse(r, domainErr, nil)

			Convey("Then the response should have the correct status code, headers and body", func() {
				So(r.Code, ShouldEqual, http.StatusConflict)
				So(r.Header().Get("Content-Type"), ShouldEqual, "application/json")

				expectedResult := models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(domainErr), models.NewFieldSource("/username"))
				actualResult := &models.APIError{}
				err := json.Unmarshal(r.Body.Bytes(), actualResult)
				So(err, ShouldBeNil)
				So(actualResult, ShouldResemble, expectedResult)
			})
		})
	})
}
