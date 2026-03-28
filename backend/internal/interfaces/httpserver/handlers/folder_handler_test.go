package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"
	"secure-file-sharing/backend/internal/interfaces/httpserver/pagination"
	applicationmocks "secure-file-sharing/backend/internal/mocks/application"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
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
		CreatedAt:           time.Now().UTC().Round(0),
		UpdatedAt:           time.Now().UTC().Round(0),
	}

	testSharedFolder = &models.SharedFolder{
		Folder:       testFolder,
		EncryptedKey: testEncryptedFolderKey,
		SharedAt:     time.Now(),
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

func TestFolderHandler_GetFolders(t *testing.T) {
	Convey("Given a FolderHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFolderService := applicationmocks.NewMockFolderService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFolderHandler(mockFolderService, mockLogger)

		Convey("When a valid get folders request is made", func() {
			parentID := testParentFolderID.String()
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/folders?parentId="+parentID+"&scope=owned&pageSize=10&page=1", nil)
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				GetFolders(req.Context(), testUserID, &parentID, models.ScopeOwned, 10, 0).
				Return([]*models.SharedFolder{testSharedFolder}, 1, nil)

			handler.GetFolders(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with the folder list", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var listResponse dto.FolderMetadataListResponse
				err := json.NewDecoder(res.Body).Decode(&listResponse)
				So(err, ShouldBeNil)

				expected := &dto.FolderMetadataListResponse{
					Items: []*dto.FolderMetadataResponse{
						{
							FolderID:            testFolder.ID,
							ParentID:            testFolder.ParentID,
							EncryptedFolderName: testFolder.EncryptedFolderName,
							EncryptedFolderKey:  testEncryptedFolderKey,
							CreatedAt:           testFolder.CreatedAt,
							DeletedAt:           testFolder.DeletedAt,
						},
					},
					Pagination: pagination.GetPaginationResponse(&pagination.Params{Page: 1, PageSize: 10}, 1),
				}

				So(listResponse, ShouldResemble, *expected)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/folders", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetFolders(rec, req)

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

		Convey("When the scope parameter is invalid", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/folders?scope=invalid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid folder scope parameter", gomock.Any())

			handler.GetFolders(rec, req)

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

		Convey("When the parentId is invalid", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/folders?parentId=not-a-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid parent folder id", gomock.Any())

			handler.GetFolders(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 400 Bad Request with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusBadRequest)

				expectedResponse := models.NewAPIError(models.CodeBadRequest, "The provided parent folder Id is not valid.", models.NewFieldSource("parentId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When pagination parameters are invalid", func() {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/folders?page=0", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid pagination parameters", gomock.Any())

			handler.GetFolders(rec, req)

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

		Convey("When the folder service returns an error", func() {
			parentID := testParentFolderID.String()
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/folders?parentId="+parentID, nil)
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				GetFolders(req.Context(), testUserID, &parentID, models.ScopeOwned, 20, 0).
				Return(nil, 0, errors.New("folder service failed"))

			mockLogger.EXPECT().Error("failed to get folders", gomock.Any())

			handler.GetFolders(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 500 Internal Server Error with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusInternalServerError)

				expectedResponse := models.NewAPIError(models.CodeInternalError, "An internal server error occurred", nil)

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})
	})
}

func TestFolderHandler_GetFolder(t *testing.T) {
	Convey("Given a FolderHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFolderService := applicationmocks.NewMockFolderService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFolderHandler(mockFolderService, mockLogger)

		Convey("When a valid get folder request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			folderCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
			req := httptest.NewRequestWithContext(folderCtx, http.MethodGet, "/folders/"+testFolderID.String(), nil)
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				GetFolder(req.Context(), testUserID, testFolderID).
				Return(testSharedFolder, nil)

			handler.GetFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 200 OK with the folder metadata", func() {
				So(res.StatusCode, ShouldEqual, http.StatusOK)

				var folderResponse dto.FolderMetadataResponse
				err := json.NewDecoder(res.Body).Decode(&folderResponse)
				So(err, ShouldBeNil)
				So(folderResponse.FolderID, ShouldEqual, testFolder.ID)
				So(folderResponse.ParentID, ShouldResemble, testFolder.ParentID)
				So(folderResponse.EncryptedFolderName, ShouldEqual, testFolder.EncryptedFolderName)
				So(folderResponse.EncryptedFolderKey, ShouldEqual, testSharedFolder.EncryptedKey)
				So(folderResponse.CreatedAt, ShouldResemble, testFolder.CreatedAt)
			})
		})

		Convey("When no user claims are found in the context", func() {
			req := httptest.NewRequest(http.MethodGet, "/folders/"+testFolderID.String(), nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.GetFolder(rec, req)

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

		Convey("When an invalid folder ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", "invalid-uuid")
			folderCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
			req := httptest.NewRequestWithContext(folderCtx, http.MethodGet, "/folders/invalid-uuid", nil)
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid folder id", gomock.Any())

			handler.GetFolder(rec, req)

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

		Convey("When the folder service returns a not found error", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			folderCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
			req := httptest.NewRequestWithContext(folderCtx, http.MethodGet, "/folders/"+testFolderID.String(), nil)
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				GetFolder(req.Context(), testUserID, testFolderID).
				Return(nil, domainerrors.ErrFolderNotFound)

			mockLogger.EXPECT().Error("failed to get folder", gomock.Any())

			handler.GetFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 404 Not Found with the correct error message", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNotFound)

				expectedResponse := models.NewAPIError(models.CodeNotFound, "The specified folder was not found.", models.NewParamSource("folderId"))

				var apiError models.APIError
				err := json.NewDecoder(res.Body).Decode(&apiError)
				So(err, ShouldBeNil)
				So(apiError, ShouldResemble, *expectedResponse)
			})
		})

		Convey("When the folder service returns an error", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			folderCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)
			req := httptest.NewRequestWithContext(folderCtx, http.MethodGet, "/folders/"+testFolderID.String(), nil)
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().
				GetFolder(req.Context(), testUserID, testFolderID).
				Return(nil, errors.New("get folder error"))

			mockLogger.EXPECT().Error("failed to get folder", gomock.Any())

			handler.GetFolder(rec, req)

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

func TestFolderHandler_RenameFolder(t *testing.T) {
	Convey("Given a FolderHandler with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockFolderService := applicationmocks.NewMockFolderService(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		ctx := middleware.ContextWithClaims(context.Background(), testClaims)
		handler := NewFolderHandler(mockFolderService, mockLogger)
		requestBody, err := json.Marshal(dto.RenameFolderRequest{EncryptedFolderName: "enc-new-folder"})
		So(err, ShouldBeNil)

		Convey("When a valid rename folder request is made", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/folders/"+testFolderID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().RenameFolder(req.Context(), testUserID, testFolderID, "enc-new-folder").Return(nil)

			handler.RenameFolder(rec, req)

			res := rec.Result()

			Convey("Then the response status should be 204 No Content", func() {
				So(res.StatusCode, ShouldEqual, http.StatusNoContent)
			})
		})

		Convey("When user claims are missing from context", func() {
			req := httptest.NewRequest(http.MethodPatch, "/folders/"+testFolderID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to get user claims from context", gomock.Any())

			handler.RenameFolder(rec, req)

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

		Convey("When an invalid folder ID is provided", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", "invalid-uuid")
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/folders/invalid-uuid", bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("invalid folder id", gomock.Any())

			handler.RenameFolder(rec, req)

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

		Convey("When the request body is invalid", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/folders/"+testFolderID.String(), bytes.NewReader([]byte("{")))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("failed to decode rename folder request body", gomock.Any())

			handler.RenameFolder(rec, req)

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

		Convey("When encrypted folder name is missing", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			emptyNameBody, err := json.Marshal(dto.RenameFolderRequest{EncryptedFolderName: ""})
			So(err, ShouldBeNil)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/folders/"+testFolderID.String(), bytes.NewReader(emptyNameBody))
			rec := httptest.NewRecorder()

			mockLogger.EXPECT().Error("encrypted folder name not provided")

			handler.RenameFolder(rec, req)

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

		Convey("When RenameFolder fails", func() {
			routeCtx := chi.NewRouteContext()
			routeCtx.URLParams.Add("folderId", testFolderID.String())
			reqCtx := context.WithValue(ctx, chi.RouteCtxKey, routeCtx)

			req := httptest.NewRequestWithContext(reqCtx, http.MethodPatch, "/folders/"+testFolderID.String(), bytes.NewReader(requestBody))
			rec := httptest.NewRecorder()

			mockFolderService.EXPECT().RenameFolder(req.Context(), testUserID, testFolderID, "enc-new-folder").Return(errors.New("rename error"))
			mockLogger.EXPECT().Error("failed to rename folder", gomock.Any())

			handler.RenameFolder(rec, req)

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
