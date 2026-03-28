package application

import (
	"bytes"
	"context"
	"errors"
	"io"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testUserID            = uuid.New()
	testRecipientUserID   = uuid.New()
	testFileID            = uuid.New()
	testFilesBucketName   = "test-files-bucket"
	testEncryptedFileName = "encrypted_test_file.txt"
	testEncryptedFileKey  = "encrypted_file_key"
	testFileHash          = "test_file_hash"
	testFileSize          = int64(1024) // 1 KB
	testFileReader        = bytes.NewReader(make([]byte, int(testFileSize)))
	testFileReadCloser    = io.NopCloser(testFileReader)

	testFile = &models.File{
		ID:                testFileID,
		OwnerID:           testUserID,
		EncryptedFileName: testEncryptedFileName,
		ObjectName:        testFileID.String(),
		FileHash:          testFileHash,
		SizeInBytes:       testFileSize,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	testSharedFile = &models.SharedFile{
		File:         testFile,
		EncryptedKey: testEncryptedFileKey,
		SharedAt:     time.Now(),
	}

	testSharedUser = &models.SharedUser{
		UserID:   exampleUser.ID,
		Username: exampleUsername,
		Email:    exampleUser.Email,
		SharedAt: time.Now(),
	}

	errExample = errors.New("example error")
)

func TestFileService_UploadFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When UploadFile is called with valid parameters", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is uploaded and metadata is stored successfully", func() {
				err := fileService.UploadFile(ctx, testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldBeNil)
			})
		})

		Convey("When UploadFile is called with a nil UUID folder", func() {
			folderID := uuid.Nil

			Convey("Then a folder id invalid error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, domainerrors.ErrFolderIDInvalid)
			})
		})

		Convey("When UploadFile is called with a folder that does not exist", func() {
			folderID := uuid.New()

			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, folderID.String()).
				Return(nil, domainerrors.ErrFolderNotFound)

			Convey("Then a folder not found error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, domainerrors.ErrFolderNotFound)
			})
		})

		Convey("When UploadFile fails to load the folder", func() {
			folderID := uuid.New()

			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, folderID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UploadFile is called for a deleted folder", func() {
			folderID := uuid.New()
			folder := &models.Folder{
				ID:      folderID,
				OwnerID: testUserID,
				Deleted: true,
			}

			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, folderID.String()).
				Return(folder, nil)

			Convey("Then a folder not found error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, domainerrors.ErrFolderNotFound)
			})
		})

		Convey("When UploadFile is called for a folder owned by another user", func() {
			folderID := uuid.New()
			folder := &models.Folder{
				ID:      folderID,
				OwnerID: uuid.New(),
				Deleted: false,
			}

			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, folderID.String()).
				Return(folder, nil)

			Convey("Then a folder not found error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, domainerrors.ErrFolderNotFound)
			})
		})

		Convey("When UploadFile is called with a valid folder", func() {
			folderID := uuid.New()
			folder := &models.Folder{
				ID:      folderID,
				OwnerID: testUserID,
				Deleted: false,
			}

			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, folderID.String()).
				Return(folder, nil)

			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				DoAndReturn(func(_ context.Context, file *models.File) error {
					So(file.FolderID, ShouldNotBeNil)
					So(*file.FolderID, ShouldEqual, folderID)
					return nil
				})

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the upload succeeds", func() {
				err := fileService.UploadFile(ctx, testUserID, &folderID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldBeNil)
			})
		})

		Convey("When UploadFile fails to upload the file to storage", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UploadFile fails to create the file record", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UploadFile fails to create the share record", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UploadFile fails to create the file audit log event", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, nil, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_DownloadFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When DownloadFile is called with valid parameters", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return(testEncryptedFileName, testFileSize, nil)

			mockFileStorage.EXPECT().
				DownloadFile(ctx, testFilesBucketName, testFileID.String()).
				Return(testFileReadCloser, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is downloaded successfully", func() {
				encryptedFileName, fileSize, reader, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
				So(encryptedFileName, ShouldEqual, testEncryptedFileName)
				So(fileSize, ShouldEqual, testFileSize)
				So(reader, ShouldNotBeNil)
			})
		})

		Convey("When DownloadFile fails to check share exists", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DownloadFile is called for a file the user does not have access to", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When DownloadFile fails to get file metadata", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return("", int64(0), errExample)

			Convey("Then an error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DownloadFile fails to download the file from storage", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return(testEncryptedFileName, testFileSize, nil)

			mockFileStorage.EXPECT().
				DownloadFile(ctx, testFilesBucketName, testFileID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DownloadFile fails to create the audit log event", func() {
			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return(testEncryptedFileName, testFileSize, nil)

			mockFileStorage.EXPECT().
				DownloadFile(ctx, testFilesBucketName, testFileID.String()).
				Return(testFileReadCloser, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_GetFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFile is called with valid parameters", func() {
			mockShareRepo.EXPECT().
				GetSharedFile(ctx, testUserID.String(), testFileID.String()).
				Return(testSharedFile, nil)

			Convey("Then the file metadata and encrypted file key are retrieved successfully", func() {
				sharedFile, err := fileService.GetFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
				So(sharedFile, ShouldResemble, testSharedFile)
			})
		})

		Convey("When GetFile fails to get shared file record", func() {
			mockShareRepo.EXPECT().
				GetSharedFile(ctx, testUserID.String(), testFileID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				_, err := fileService.GetFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When GetFile is called for a file the user does not have access to", func() {
			mockShareRepo.EXPECT().
				GetSharedFile(ctx, testUserID.String(), testFileID.String()).
				Return(nil, domainerrors.ErrShareNotFound)

			Convey("Then a file access denied error is returned", func() {
				_, err := fileService.GetFile(ctx, testUserID, testFileID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})
	})
}

func TestFileService_GetFiles(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFiles is called with valid parameters", func() {
			mockShareRepo.EXPECT().
				GetSharedFiles(ctx, testUserID.String(), nil, models.ScopeOwned, 10, 0).
				Return([]*models.SharedFile{testSharedFile}, 1, nil)

			Convey("Then the list of file metadata and encrypted file keys are retrieved successfully", func() {
				sharedFiles, totalCount, err := fileService.GetFiles(ctx, testUserID, nil, models.ScopeOwned, 10, 0)
				So(err, ShouldBeNil)
				So(totalCount, ShouldEqual, 1)
				So(sharedFiles, ShouldHaveLength, 1)
				So(sharedFiles[0], ShouldResemble, testSharedFile)
			})
		})

		Convey("When GetFiles fails to get the shared files", func() {
			mockShareRepo.EXPECT().
				GetSharedFiles(ctx, testUserID.String(), nil, models.ScopeOwned, 10, 0).
				Return(nil, 0, errExample)

			Convey("Then an error is returned", func() {
				_, _, err := fileService.GetFiles(ctx, testUserID, nil, models.ScopeOwned, 10, 0)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_GetFileShares(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()
		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFileShares is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				GetSharedUsers(ctx, testFileID.String(), 10, 0).
				Return([]*models.SharedUser{testSharedUser}, 1, nil)

			Convey("Then the list of shared users is retrieved successfully", func() {
				sharedUsers, totalCount, err := fileService.GetFileShares(ctx, testUserID, testFileID, 10, 0)
				So(err, ShouldBeNil)
				So(totalCount, ShouldEqual, 1)
				So(sharedUsers, ShouldHaveLength, 1)
				So(sharedUsers[0], ShouldResemble, testSharedUser)
			})
		})

		Convey("When GetFileShares fails to check file ownership", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				_, _, err := fileService.GetFileShares(ctx, testUserID, testFileID, 10, 0)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When GetFileShares is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				_, _, err := fileService.GetFileShares(ctx, testUserID, testFileID, 10, 0)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When GetFileShares fails to get the shared users", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				GetSharedUsers(ctx, testFileID.String(), 10, 0).
				Return(nil, 0, errExample)

			Convey("Then an error is returned", func() {
				_, _, err := fileService.GetFileShares(ctx, testUserID, testFileID, 10, 0)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_ShareFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When ShareFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is shared successfully", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err, ShouldBeNil)
			})
		})

		Convey("When ShareFile is called to share a file with the owner themselves", func() {
			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testUserID, testEncryptedFileKey)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrCannotShareFileWithSelf)
			})
		})

		Convey("When ShareFile fails to check file ownership", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When ShareFile is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When ShareFile fails to check recipient user existence", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When ShareFile is called for a non-existent recipient user", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(false, nil)

			Convey("Then a recipient not found error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrRecipientNotFound)
			})
		})

		Convey("When ShareFile fails to check if recipient already has access", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When ShareFile is called for a file already shared with the recipient", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			Convey("Then a file already shared error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAlreadySharedWithUser)
			})
		})

		Convey("When ShareFile fails to create the share record", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When ShareFile fails to create the audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				CheckShareExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_UnshareFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When UnshareFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				DeleteShare(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is unshared successfully", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err, ShouldBeNil)
			})
		})

		Convey("When UnshareFile is called with the same user as the recipient", func() {
			Convey("Then the correct error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testUserID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrCannotUnshareFileWithSelf)
			})
		})

		Convey("When UnshareFile fails to check file ownership", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UnshareFile is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When UnshareFile fails to delete the share record", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				DeleteShare(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UnshareFile is called for a file that is not shared with the recipient", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				DeleteShare(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then the correct error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileNotSharedWithUser)
			})
		})

		Convey("When UnshareFile fails to create the audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockShareRepo.EXPECT().
				DeleteShare(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_RenameFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)
		encryptedFileName := "enc-new-name"

		Convey("When RenameFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)
			mockFileRepo.EXPECT().
				UpdateEncryptedFileName(ctx, testFileID.String(), encryptedFileName).
				Return(true, nil)
			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is renamed successfully", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldBeNil)
			})
		})

		Convey("When RenameFile is called with an empty encrypted file name", func() {
			Convey("Then an encrypted file name missing error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, "")
				So(err, ShouldEqual, domainerrors.ErrEncryptedFileNameMissing)
			})
		})

		Convey("When RenameFile fails to check file ownership", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RenameFile is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When RenameFile fails to update the encrypted file name", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)
			mockFileRepo.EXPECT().
				UpdateEncryptedFileName(ctx, testFileID.String(), encryptedFileName).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RenameFile is called for a file that is not updated", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)
			mockFileRepo.EXPECT().
				UpdateEncryptedFileName(ctx, testFileID.String(), encryptedFileName).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When RenameFile fails to create the audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)
			mockFileRepo.EXPECT().
				UpdateEncryptedFileName(ctx, testFileID.String(), encryptedFileName).
				Return(true, nil)
			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RenameFile(ctx, testUserID, testFileID, encryptedFileName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_DeleteFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When DeleteFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is marked as deleted successfully", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
			})
		})

		Convey("When DeleteFile is called on a file that has already been deleted", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(false, nil)

			Convey("Then no error is returned and no audit log event is created", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
			})
		})

		Convey("When DeleteFile is called and CheckUserOwnsFile fails", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DeleteFile is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When DeleteFile fails to mark the file as deleted", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DeleteFile fails to create the audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.DeleteFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}

func TestFileService_RestoreFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockFolderRepo, mockUserRepo, mockShareRepo, mockAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When RestoreFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the file is restored successfully", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
			})
		})

		Convey("When RestoreFile is called on a file that is not deleted", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(false, nil)

			Convey("Then no error is returned and no audit log event is created", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
			})
		})

		Convey("When RestoreFile is called and CheckUserOwnsFile fails", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RestoreFile is called for a file the user does not own", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When RestoreFile fails to restore the file", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RestoreFile fails to create the audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(true, nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}
