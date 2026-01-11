package apierrors

import (
	"errors"
	"net/http"
	"secure-file-sharing/backend/internal/domain/domainerrors"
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
			name:           "Unauthorized returns 401",
			errorCode:      models.CodeUnauthorized,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Forbidden returns 403",
			errorCode:      models.CodeForbidden,
			expectedStatus: http.StatusForbidden,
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
			name:           "RequestEntityTooLarge returns 413",
			errorCode:      models.CodeRequestEntityTooLarge,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "UnprocessableEntity returns 422",
			errorCode:      models.CodeUnprocessableEntity,
			expectedStatus: http.StatusUnprocessableEntity,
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

	Convey("GetStatusCodeFromAPIErrorCode maps codes correctly", t, func() {
		for _, tc := range testCases {
			Convey(tc.name, func() {
				So(GetStatusCodeFromAPIErrorCode(tc.errorCode), ShouldEqual, tc.expectedStatus)
			})
		}
	})
}

// This does not test every possible domain error, just some examples to verify mapping works
func TestGetAPIErrorFromDomainError(t *testing.T) {
	testCases := []struct {
		name                string
		domainError         error
		expectedCode        models.Code
		expectedDescription string
		expectedSourceName  string
		expectedSourceType  models.SourceType
	}{
		{
			name:                "ErrUsernameAlreadyExists maps correctly",
			domainError:         domainerrors.ErrUsernameAlreadyExists,
			expectedCode:        models.CodeConflict,
			expectedDescription: "The username is already taken.",
			expectedSourceName:  "/username",
			expectedSourceType:  models.SourceTypeField,
		},
		{
			name:                "ErrUsernameNotFound maps correctly",
			domainError:         domainerrors.ErrUsernameNotFound,
			expectedCode:        models.CodeNotFound,
			expectedDescription: "The username does not exist.",
			expectedSourceName:  "/username",
			expectedSourceType:  models.SourceTypeField,
		},
		{
			name:                "Unknown error returns InternalServerError",
			domainError:         errors.New("unknown error"),
			expectedCode:        models.CodeInternalError,
			expectedDescription: "An internal server error occurred",
			expectedSourceName:  "",
			expectedSourceType:  "",
		},
	}

	Convey("getAPIErrorFromDomainError maps domain errors correctly", t, func() {
		for _, tc := range testCases {
			Convey(tc.name, func() {
				apiErr := GetAPIErrorFromDomainError(tc.domainError)
				So(apiErr.Code, ShouldEqual, tc.expectedCode)
				So(apiErr.Description, ShouldEqual, tc.expectedDescription)
				if tc.expectedSourceName != "" {
					So(apiErr.Source.Name, ShouldEqual, tc.expectedSourceName)
					So(apiErr.Source.Type, ShouldEqual, tc.expectedSourceType)
				} else {
					So(apiErr.Source, ShouldBeNil)
				}
			})
		}
	})
}
