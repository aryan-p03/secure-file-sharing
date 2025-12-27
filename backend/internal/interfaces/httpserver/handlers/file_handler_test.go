package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testUserID = uuid.New()

	testEncryptedFileName = "encrypted-file.txt"
	testEncryptedFileKey  = "encrypted-file-key"
	testFileHash          = "file-hash"

	testRequestFields = map[string]string{
		"encrypted_file_name": testEncryptedFileName,
		"encrypted_file_key":  testEncryptedFileKey,
		"file_hash":           testFileHash,
	}

	testFileContent = []byte("This is a test file content")
	testFileSize    = int64(len(testFileContent))
)

func createMultipartRequest(ctx context.Context, fields map[string]string, fileFieldName string, fileName string, fileContent []byte) (*http.Request, *bytes.Buffer) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if fileFieldName != "" {
		part, err := writer.CreateFormFile(fileFieldName, fileName)
		So(err, ShouldBeNil)
		_, err = part.Write(fileContent)
		So(err, ShouldBeNil)
	}

	for k, v := range fields {
		err := writer.WriteField(k, v)
		So(err, ShouldBeNil)
	}

	err := writer.Close()
	So(err, ShouldBeNil)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, body
}

func TestFileHandler_UploadFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithUserID(context.Background(), testUserID)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid file upload request is made", func() {
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UploadFile(req.Context(), testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, gomock.Any()).Return(nil)

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 201 Created", func() {
				So(res.StatusCode, ShouldEqual, http.StatusCreated)
			})
		})

		Convey("When the file upload request exceeds the maximum allowed size", func() {
			largeContent := make([]byte, MaxFileSize+1)
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, largeContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("uploaded file size exceeds the maximum limit", gomock.Any())

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 413 Payload Too Large with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusRequestEntityTooLarge)

				expectedResponse := models.NewAPIError(models.CodeRequestEntityTooLarge, "The maximum allowed file size is 100 MB.", models.NewFieldSource("/file"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When a file upload request is made with missing file", func() {
			req, _ := createMultipartRequest(ctx, testRequestFields, "", "", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("file is missing from form", gomock.Any())

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "No file was provided in the request.", models.NewFieldSource("/file"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted file name is missing", func() {
			fields := map[string]string{
				"encrypted_file_key": testEncryptedFileKey,
				"file_hash":          testFileHash,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file name not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file name is required.", models.NewFieldSource("/encrypted_file_name"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted file key is missing", func() {
			fields := map[string]string{
				"encrypted_file_name": testEncryptedFileName,
				"file_hash":           testFileHash,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file key not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file key is required.", models.NewFieldSource("/encrypted_file_key"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the file hash is missing", func() {
			fields := map[string]string{
				"encrypted_file_name": testEncryptedFileName,
				"encrypted_file_key":  testEncryptedFileKey,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("file hash not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The file hash is required.", models.NewFieldSource("/file_hash"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When UploadFile fails", func() {
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UploadFile(req.Context(), testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, gomock.Any()).Return(errors.New("upload error"))

			mockLogger.EXPECT().Error("failed to upload file", gomock.Any())

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 500 Internal Server Error", func() {
				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := apierrors.NewInternalServerError()

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}
