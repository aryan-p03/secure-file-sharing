package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testFolderID            = uuid.New()
	testParentFolderID      = uuid.New()
	testEncryptedFolderName = "encrypted-folder-name"
	testEncryptedFolderKey  = "encrypted-folder-key"

	testFolder = &models.Folder{
		ID:                  testFolderID,
		OwnerID:             testUserID,
		ParentID:            &testParentFolderID,
		EncryptedFolderName: testEncryptedFolderName,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	validCreateFolderRequest = dto.CreateFolderRequest{
		ParentID:            &testParentFolderID,
		EncryptedFolderName: testEncryptedFolderName,
		EncryptedFolderKey:  testEncryptedFolderKey,
	}
)

func TestFolderHandler_CreateFolder(t *testing.T) {
	Convey("Given a FolderHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFolderService := applicationmocks.NewMockFolderService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFolderHandler(mockFolderService, mockLogger)

		Convey("When a valid create folder request is made", func() {
			requestBody, err := json.Marshal(validCreateFolderRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/folders", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				CreateFolder(req.Context(), testUserID, testEncryptedFolderName, testEncryptedFolderKey, &testParentFolderID).
				Return(testFolder, nil)

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 201 Created with the folder response", func() {
				So(res.StatusCode, ShouldEqual, http.StatusCreated)

				var folderResponse dto.FolderResponse
				err := json.NewDecoder(res.Body).Decode(&folderResponse)
				So(err, ShouldBeNil)
				So(folderResponse.FolderID, ShouldEqual, testFolder.ID)
				So(folderResponse.ParentID, ShouldResemble, testFolder.ParentID)
				So(folderResponse.EncryptedFolderName, ShouldEqual, testFolder.EncryptedFolderName)
				So(folderResponse.CreatedAt, ShouldResemble, testFolder.CreatedAt)
				So(folderResponse.UpdatedAt, ShouldResemble, testFolder.UpdatedAt)
			})
		})

		Convey("When the request context is missing user claims", func() {
			requestBody, err := json.Marshal(validCreateFolderRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/folders", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 401 Unauthorized with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusUnauthorized)

				expectedResponse := models.NewAPIError(models.CodeUnauthorized, "Authentication is required to access this resource.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the request body is invalid", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/folders", bytes.NewReader([]byte("not-json")))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode create folder request body", gomock.Any())

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The request body is invalid or malformed.", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted folder name is missing", func() {
			requestBody, err := json.Marshal(dto.CreateFolderRequest{
				ParentID:           &testParentFolderID,
				EncryptedFolderKey: testEncryptedFolderKey,
			})
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/folders", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted folder name not provided")

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted folder name is required.", models.NewFieldSource("encryptedFolderName"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted folder key is missing", func() {
			requestBody, err := json.Marshal(dto.CreateFolderRequest{
				ParentID:            &testParentFolderID,
				EncryptedFolderName: testEncryptedFolderName,
			})
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/folders", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted folder key not provided")

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted folder key is required.", models.NewFieldSource("encryptedFolderKey"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the folder service returns an error", func() {
			requestBody, err := json.Marshal(validCreateFolderRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/folders", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				CreateFolder(req.Context(), testUserID, testEncryptedFolderName, testEncryptedFolderKey, &testParentFolderID).
				Return(nil, domainerrors.ErrParentFolderNotFound)

			mockLogger.EXPECT().Error("failed to create folder", gomock.Any())

			handler.CreateFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 404 Not Found with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNotFound)

				expectedResponse := models.NewAPIError(models.CodeNotFound, "The specified parent folder was not found.", models.NewFieldSource("parentId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}
