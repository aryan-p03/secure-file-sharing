package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testUserID            = uuid.New()
	testUsername          = "testuser"
	testEmail             = "testuser@example.com"
	testRecipientUserID   = uuid.New()
	testRecipientUsername = "recipientuser"
	testRecipientEmail    = "recipientuser@example.com"
	testFileID            = uuid.New()
	testTime              = time.Now().UTC().Round(0)

	testClaims = &models.AuthClaims{
		UserID:    testUserID,
		Username:  testUsername,
		Email:     testEmail,
		TokenType: models.AccessToken,
	}

	testEncryptedFileName = "encrypted-file.txt"
	testEncryptedFileKey  = "encrypted-file-key"
	testFileHash          = "file-hash"

	testRequestFields = map[string]string{
		"encryptedFileName": testEncryptedFileName,
		"encryptedFileKey":  testEncryptedFileKey,
		"fileHash":          testFileHash,
	}

	testFileContent    = []byte("This is a test file content")
	testFileReadCloser = io.NopCloser(bytes.NewReader(testFileContent))
	testFileSize       = int64(len(testFileContent))

	testFile = &models.File{
		ID:                testFileID,
		OwnerID:           testUserID,
		EncryptedFileName: testEncryptedFileName,
		ObjectName:        testFileID.String(),
		FileHash:          testFileHash,
		SizeInBytes:       testFileSize,
		CreatedAt:         testTime,
		UpdatedAt:         testTime,
		DeletedAt:         &testTime,
	}

	testSharedFile = &models.SharedFile{
		File:         testFile,
		EncryptedKey: testEncryptedFileKey,
		SharedAt:     testTime,
	}

	testSharedUser = &models.SharedUser{
		UserID:   testRecipientUserID,
		Username: testRecipientUsername,
		Email:    testRecipientEmail,
		SharedAt: testTime,
	}

	validShareFileRequest = dto.ShareFileRequest{
		RecipientUserID:  testRecipientUserID,
		EncryptedFileKey: testEncryptedFileKey,
	}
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

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid file upload request is made", func() {
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UploadFile(req.Context(), testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, gomock.Any()).Return(nil)

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 201 Created", func() {
				So(res.StatusCode, ShouldEqual, http.StatusCreated)
			})
		})

		Convey("When a valid folderId is provided", func() {
			fields := map[string]string{
				"encryptedFileName": testEncryptedFileName,
				"encryptedFileKey":  testEncryptedFileKey,
				"fileHash":          testFileHash,
				"folderId":          testFolderID.String(),
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			folderID := testFolderID
			mockFileService.EXPECT().UploadFile(req.Context(), testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, gomock.Any()).Return(nil)

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 201 Created", func() {
				So(res.StatusCode, ShouldEqual, http.StatusCreated)
			})
		})

		Convey("When the request context is missing user claims", func() {
			req, _ := createMultipartRequest(context.Background(), testRequestFields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.UploadFile(rec, req)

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

		Convey("When the file upload request exceeds the maximum allowed size", func() {
			largeContent := make([]byte, MaxFileSize+1)
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, largeContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("uploaded file size exceeds the maximum limit", gomock.Any())

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 413 Payload Too Large with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusRequestEntityTooLarge)

				expectedResponse := models.NewAPIError(models.CodeRequestEntityTooLarge, "The maximum allowed file size is 100 MB.", models.NewFieldSource("file"))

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

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "No file was provided in the request.", models.NewFieldSource("file"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted file name is missing", func() {
			fields := map[string]string{
				"encryptedFileKey": testEncryptedFileKey,
				"fileHash":         testFileHash,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file name not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file name is required.", models.NewFieldSource("encryptedFileName"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the encrypted file key is missing", func() {
			fields := map[string]string{
				"encryptedFileName": testEncryptedFileName,
				"fileHash":          testFileHash,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file key not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file key is required.", models.NewFieldSource("encryptedFileKey"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the file hash is missing", func() {
			fields := map[string]string{
				"encryptedFileName": testEncryptedFileName,
				"encryptedFileKey":  testEncryptedFileKey,
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("file hash not provided")

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The file hash is required.", models.NewFieldSource("fileHash"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When UploadFile fails", func() {
			req, _ := createMultipartRequest(ctx, testRequestFields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UploadFile(req.Context(), testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, gomock.Any()).Return(errors.New("upload error"))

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

		Convey("When an invalid folderId is provided", func() {
			fields := map[string]string{
				"encryptedFileName": testEncryptedFileName,
				"encryptedFileKey":  testEncryptedFileKey,
				"fileHash":          testFileHash,
				"folderId":          "not-a-uuid",
			}
			req, _ := createMultipartRequest(ctx, fields, "file", testEncryptedFileName, testFileContent)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid folder id", gomock.Any())

			handler.UploadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided folder Id is not valid.", models.NewParamSource("folderId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestFileHandler_DownloadFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid file download request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String()+"/content", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().DownloadFile(req.Context(), testUserID, testFileID).
				Return(testEncryptedFileName, testFileSize, testFileReadCloser, nil)

			handler.DownloadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with correct headers and body", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)
				So(res.Header.Get("Content-Type"), ShouldEqual, "application/octet-stream")
				So(res.Header.Get("Content-Length"), ShouldEqual, strconv.FormatInt(testFileSize, 10))
				So(res.Header.Get("Content-Disposition"), ShouldEqual, "attachment; filename=\""+testEncryptedFileName+"\"")

				body, err := io.ReadAll(res.Body)
				So(err, ShouldBeNil)
				So(body, ShouldResemble, testFileContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodGet, "/files/"+testFileID.String()+"/content", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.DownloadFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/invalid-uuid/content", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.DownloadFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When DownloadFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String()+"/content", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().DownloadFile(req.Context(), testUserID, testFileID).
				Return("", int64(0), nil, errors.New("download error"))

			mockLogger.EXPECT().Error("failed to download file", gomock.Any())

			handler.DownloadFile(rec, req)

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

func TestFileHandler_GetFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid get file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFile(req.Context(), testUserID, testFileID).
				Return(testSharedFile, nil)

			handler.GetFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with correct file metadata", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var fileMetadataResponse dto.FileMetadataResponse
				err := json.NewDecoder(res.Body).Decode(&fileMetadataResponse)
				So(err, ShouldBeNil)

				expectedResponse := dto.FileMetadataResponse{
					FileID:            testFile.ID,
					EncryptedFileName: testFile.EncryptedFileName,
					EncryptedFileKey:  testSharedFile.EncryptedKey,
					FileHash:          testFile.FileHash,
					SizeInBytes:       testFile.SizeInBytes,
					CreatedAt:         testFile.CreatedAt,
					SharedAt:          testSharedFile.SharedAt,
					DeletedAt:         testFile.DeletedAt,
				}

				So(fileMetadataResponse, ShouldResemble, expectedResponse)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodGet, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/invalid-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.GetFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFile(req.Context(), testUserID, testFileID).
				Return(nil, errors.New("get file error"))

			mockLogger.EXPECT().Error("failed to get file", gomock.Any())

			handler.GetFile(rec, req)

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

func TestFileHandler_GetFiles(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid get files request is made", func() {
			folderID := testFolderID.String()
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files?scope=owned&folderId="+folderID+"&pageSize=10&page=1", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFiles(req.Context(), testUserID, &folderID, models.ScopeOwned, 10, 0).
				Return([]*models.SharedFile{testSharedFile}, 1, nil)

			handler.GetFiles(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with correct file metadata list", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var fileMetadataList dto.FileMetadataListResponse
				err := json.NewDecoder(res.Body).Decode(&fileMetadataList)
				So(err, ShouldBeNil)

				expectedResponse := dto.FileMetadataListResponse{
					Items: []*dto.FileMetadataResponse{
						{
							FileID:            testFile.ID,
							EncryptedFileName: testFile.EncryptedFileName,
							EncryptedFileKey:  testSharedFile.EncryptedKey,
							FileHash:          testFile.FileHash,
							SizeInBytes:       testFile.SizeInBytes,
							CreatedAt:         testFile.CreatedAt,
							SharedAt:          testSharedFile.SharedAt,
							DeletedAt:         testFile.DeletedAt,
						},
					},
					Pagination: &dto.PaginationResponse{
						Page:            1,
						PageSize:        10,
						TotalItems:      1,
						TotalPages:      1,
						HasNextPage:     false,
						HasPreviousPage: false,
					},
				}

				So(fileMetadataList, ShouldResemble, expectedResponse)
			})
		})

		Convey("When no user claims are found in the context", func() {
			req := httptest.NewRequest(http.MethodGet, "/files?pageSize=10&page=1", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetFiles(rec, req)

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

		Convey("When an invalid scope parameter is provided", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files?scope=invalid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid scope parameter", gomock.Any())

			handler.GetFiles(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The 'scope' parameter is invalid. Allowed values are 'owned', 'shared_with_me', 'shared_with_others' and 'deleted'.", models.NewParamSource("scope"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When an invalid folderId is provided", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files?folderId=not-a-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid folder id", gomock.Any())

			handler.GetFiles(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided folder Id is not valid.", models.NewParamSource("folderId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When an invalid page pagination parameter is provided", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files?page=0", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid pagination parameters", gomock.Any())

			handler.GetFiles(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The 'page' parameter must be a positive integer.", models.NewParamSource("page"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetFiles fails", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files?pageSize=10&page=1", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFiles(req.Context(), testUserID, nil, models.ScopeOwned, 10, 0).
				Return(nil, 0, errors.New("get files error"))

			mockLogger.EXPECT().Error("failed to get files", gomock.Any())

			handler.GetFiles(rec, req)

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

func TestFileHandler_GetFileShares(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid get file shares request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String()+"/shares", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFileShares(req.Context(), testUserID, testFileID, 20, 0).
				Return([]*models.SharedUser{testSharedUser}, 1, nil)

			handler.GetFileShares(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with correct file shares list", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var fileShareResponse dto.FileShareListResponse
				err := json.NewDecoder(res.Body).Decode(&fileShareResponse)
				So(err, ShouldBeNil)

				expectedResponse := dto.FileShareListResponse{
					Items: []*dto.FileShareResponse{
						{
							UserID:   testSharedUser.UserID,
							Username: testSharedUser.Username,
							Email:    testSharedUser.Email,
							SharedAt: testSharedUser.SharedAt,
						},
					},
					Pagination: &dto.PaginationResponse{
						Page:            1,
						PageSize:        20,
						TotalItems:      1,
						TotalPages:      1,
						HasNextPage:     false,
						HasPreviousPage: false,
					},
				}

				So(fileShareResponse, ShouldResemble, expectedResponse)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodGet, "/files/"+testFileID.String()+"/shares", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetFileShares(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/invalid-uuid/shares", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.GetFileShares(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When invalid pagination parameters are provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String()+"/shares?page=0", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid pagination parameters", gomock.Any())

			handler.GetFileShares(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The 'page' parameter must be a positive integer.", models.NewParamSource("page"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When GetFileShares fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/files/"+testFileID.String()+"/shares", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().GetFileShares(req.Context(), testUserID, testFileID, 20, 0).
				Return(nil, 0, errors.New("get file shares error"))

			mockLogger.EXPECT().Error("failed to get file shares", gomock.Any())

			handler.GetFileShares(rec, req)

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

func TestFileHandler_ShareFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid share file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			requestBody, err := json.Marshal(validShareFileRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().ShareFile(req.Context(), testUserID, testFileID, testRecipientUserID, testEncryptedFileKey).
				Return(nil)

			handler.ShareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			requestBody, err := json.Marshal(validShareFileRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequest(http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.ShareFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			requestBody, err := json.Marshal(validShareFileRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/invalid-uuid/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.ShareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When a request with an invalid JSON body is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			invalidJSON := []byte(`{`)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(invalidJSON))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode share file request body", gomock.Any())

			handler.ShareFile(rec, req)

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

		Convey("When a request with a missing recipient user ID is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			invalidRequest := dto.ShareFileRequest{
				EncryptedFileKey: testEncryptedFileKey,
			}
			requestBody, err := json.Marshal(invalidRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("recipient user id is missing")

			handler.ShareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The recipient user ID is required.", models.NewFieldSource("recipientUserId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When a request with a missing encrypted file key is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			invalidRequest := dto.ShareFileRequest{
				RecipientUserID: testRecipientUserID,
			}
			requestBody, err := json.Marshal(invalidRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file key is missing")

			handler.ShareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file key is required.", models.NewFieldSource("encryptedFileKey"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When ShareFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			requestBody, err := json.Marshal(validShareFileRequest)
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/share", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().ShareFile(req.Context(), testUserID, testFileID, testRecipientUserID, testEncryptedFileKey).
				Return(errors.New("share file error"))

			mockLogger.EXPECT().Error("failed to share file", gomock.Any())

			handler.ShareFile(rec, req)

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

func TestFileHandler_UnshareFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid unshare file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			routeCtx.URLParams.Add("recipientUserId", testRecipientUserID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/"+testFileID.String()+"/share/"+testRecipientUserID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UnshareFile(req.Context(), testUserID, testFileID, testRecipientUserID).
				Return(nil)

			handler.UnshareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodDelete, "/files/"+testFileID.String()+"/share/"+testRecipientUserID.String(), nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.UnshareFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			routeCtx.URLParams.Add("recipientUserId", testRecipientUserID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/invalid-uuid/share/"+testRecipientUserID.String(), nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.UnshareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When an invalid recipient user ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			routeCtx.URLParams.Add("recipientUserId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/"+testFileID.String()+"/share/invalid-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid recipient user id", gomock.Any())

			handler.UnshareFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided recipient user ID is not valid.", models.NewParamSource("recipientUserId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When UnshareFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			routeCtx.URLParams.Add("recipientUserId", testRecipientUserID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/"+testFileID.String()+"/share/"+testRecipientUserID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().UnshareFile(req.Context(), testUserID, testFileID, testRecipientUserID).
				Return(errors.New("unshare file error"))

			mockLogger.EXPECT().Error("failed to unshare file", gomock.Any())

			handler.UnshareFile(rec, req)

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

func TestFileHandler_DeleteFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid delete file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().DeleteFile(req.Context(), testUserID, testFileID).
				Return(nil)

			handler.DeleteFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodDelete, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.DeleteFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/invalid-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.DeleteFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When DeleteFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/files/"+testFileID.String(), nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().DeleteFile(req.Context(), testUserID, testFileID).
				Return(errors.New("delete file error"))

			mockLogger.EXPECT().Error("failed to delete file", gomock.Any())

			handler.DeleteFile(rec, req)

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

func TestFileHandler_RestoreFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)

		Convey("When a valid restore file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/restore", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().RestoreFile(req.Context(), testUserID, testFileID).
				Return(nil)

			handler.RestoreFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodPost, "/files/"+testFileID.String()+"/restore", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.RestoreFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/invalid-uuid/restore", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.RestoreFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When RestoreFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			ctx = context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/files/"+testFileID.String()+"/restore", nil)
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().RestoreFile(req.Context(), testUserID, testFileID).
				Return(errors.New("restore file error"))

			mockLogger.EXPECT().Error("failed to restore file", gomock.Any())

			handler.RestoreFile(rec, req)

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

func TestFileHandler_RenameFile(t *testing.T) {
	Convey("Given a FileHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFileService := applicationmocks.NewMockFileService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFileHandler(mockFileService, mockLogger)
		requestBody, err := json.Marshal(dto.RenameFileRequest{EncryptedFileName: "enc-new-name"})
		So(err, ShouldBeNil)

		Convey("When a valid rename file request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/files/"+testFileID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().RenameFile(req.Context(), testUserID, testFileID, "enc-new-name").Return(nil)

			handler.RenameFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodPatch, "/files/"+testFileID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.RenameFile(rec, req)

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

		Convey("When an invalid file ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", "invalid-uuid")
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/files/invalid-uuid", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid file id", gomock.Any())

			handler.RenameFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided file Id is not valid.", models.NewParamSource("fileId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the request body is invalid", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/files/"+testFileID.String(), bytes.NewReader([]byte("{")))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode rename file request body", gomock.Any())

			handler.RenameFile(rec, req)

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

		Convey("When encrypted file name is missing", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			emptyNameBody, err := json.Marshal(dto.RenameFileRequest{EncryptedFileName: ""})
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/files/"+testFileID.String(), bytes.NewReader(emptyNameBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted file name not provided")

			handler.RenameFile(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The encrypted file name is required.", models.NewFieldSource("encryptedFileName"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When RenameFile fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("fileId", testFileID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/files/"+testFileID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFileService.EXPECT().RenameFile(req.Context(), testUserID, testFileID, "enc-new-name").Return(errors.New("rename error"))
			mockLogger.EXPECT().Error("failed to rename file", gomock.Any())

			handler.RenameFile(rec, req)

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
