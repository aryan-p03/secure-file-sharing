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

	testUserFile = &models.UserFile{
		UserID:           testUserID,
		FileID:           testFileID,
		EncryptedFileKey: testEncryptedFileKey,
		SharedAt:         time.Now(),
	}

	testFileShare = &models.FileShare{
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When UploadFile is called with valid parameters", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(nil)

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
				Return(nil)

			Convey("Then the file is uploaded and metadata is stored successfully", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldBeNil)
			})
		})

		Convey("When UploadFile fails to upload the file to storage", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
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
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When UploadFile fails to create the user file record", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(nil)

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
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

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When DownloadFile is called with valid parameters", func() {
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return(testEncryptedFileName, testFileSize, nil)

			mockFileStorage.EXPECT().
				DownloadFile(ctx, testFilesBucketName, testFileID.String()).
				Return(testFileReadCloser, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
				Return(nil)

			Convey("Then the file is downloaded successfully", func() {
				encryptedFileName, fileSize, reader, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
				So(encryptedFileName, ShouldEqual, testEncryptedFileName)
				So(fileSize, ShouldEqual, testFileSize)
				So(reader, ShouldNotBeNil)
			})
		})

		Convey("When DownloadFile fails to check user file access", func() {
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When DownloadFile is called for a file the user does not have access to", func() {
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then a file access denied error is returned", func() {
				_, _, _, err := fileService.DownloadFile(ctx, testUserID, testFileID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAccessDenied)
			})
		})

		Convey("When DownloadFile fails to get file metadata", func() {
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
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
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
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

		Convey("When DownloadFile fails to create the file audit log event", func() {
			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				GetEncryptedFileNameAndSizeByID(ctx, testFileID.String()).
				Return(testEncryptedFileName, testFileSize, nil)

			mockFileStorage.EXPECT().
				DownloadFile(ctx, testFilesBucketName, testFileID.String()).
				Return(testFileReadCloser, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFile is called with valid parameters", func() {
			mockUserFileRepo.EXPECT().
				GetFileWithKeyForUser(ctx, testUserID.String(), testFileID.String()).
				Return(testFile, testEncryptedFileKey, testUserFile.SharedAt, nil)

			Convey("Then the file metadata and encrypted file key are retrieved successfully", func() {
				fileWithKey, err := fileService.GetFile(ctx, testUserID, testFileID)
				So(err, ShouldBeNil)
				So(fileWithKey, ShouldNotBeNil)
				So(fileWithKey.File, ShouldResemble, testFile)
				So(fileWithKey.EncryptedFileKey, ShouldEqual, testUserFile.EncryptedFileKey)
				So(fileWithKey.SharedAt, ShouldResemble, testUserFile.SharedAt)
			})
		})

		Convey("When GetFile fails to get the user file record", func() {
			mockUserFileRepo.EXPECT().
				GetFileWithKeyForUser(ctx, testUserID.String(), testFileID.String()).
				Return(nil, "", time.Time{}, errExample)

			Convey("Then an error is returned", func() {
				_, err := fileService.GetFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When GetFile is called for a file the user does not have access to", func() {
			mockUserFileRepo.EXPECT().
				GetFileWithKeyForUser(ctx, testUserID.String(), testFileID.String()).
				Return(nil, "", time.Time{}, domainerrors.ErrUserFileNotFound)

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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFiles is called with valid parameters", func() {
			mockUserFileRepo.EXPECT().
				GetFilesWithKeysForUser(ctx, testUserID.String(), models.FileScopeOwned, 10, 0).
				Return([]*models.File{testFile}, []string{testEncryptedFileKey}, []time.Time{testUserFile.SharedAt}, 1, nil)

			Convey("Then the list of file metadata and encrypted file keys are retrieved successfully", func() {
				filesWithKeys, totalCount, err := fileService.GetFiles(ctx, testUserID, models.FileScopeOwned, 10, 0)
				So(err, ShouldBeNil)
				So(totalCount, ShouldEqual, 1)
				So(filesWithKeys, ShouldHaveLength, 1)
				So(filesWithKeys[0].File, ShouldResemble, testFile)
				So(filesWithKeys[0].EncryptedFileKey, ShouldEqual, testEncryptedFileKey)
				So(filesWithKeys[0].SharedAt, ShouldResemble, testUserFile.SharedAt)
			})
		})

		Convey("When GetFiles fails to get the user files", func() {
			mockUserFileRepo.EXPECT().
				GetFilesWithKeysForUser(ctx, testUserID.String(), models.FileScopeOwned, 10, 0).
				Return(nil, nil, nil, 0, errExample)

			Convey("Then an error is returned", func() {
				_, _, err := fileService.GetFiles(ctx, testUserID, models.FileScopeOwned, 10, 0)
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When GetFileShares is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				GetSharesForFile(ctx, testFileID.String(), 10, 0).
				Return([]*models.FileShare{testFileShare}, 1, nil)

			Convey("Then the list of file shares is retrieved successfully", func() {
				fileShares, totalCount, err := fileService.GetFileShares(ctx, testUserID, testFileID, 10, 0)
				So(err, ShouldBeNil)
				So(totalCount, ShouldEqual, 1)
				So(fileShares, ShouldHaveLength, 1)
				So(fileShares[0], ShouldResemble, testFileShare)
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

		Convey("When GetFileShares fails to get the file shares", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				GetSharesForFile(ctx, testFileID.String(), 10, 0).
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When ShareFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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

			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testRecipientUserID.String(), testFileID.String()).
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

			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			Convey("Then a file already shared error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileAlreadySharedWithUser)
			})
		})

		Convey("When ShareFile fails to create the user file record", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.ShareFile(ctx, testUserID, testFileID, testRecipientUserID, testEncryptedFileKey)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When ShareFile fails to create the file audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserRepo.EXPECT().
				CheckUserIDExists(ctx, testRecipientUserID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				CheckUserFileExists(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			mockUserFileRepo.EXPECT().
				CreateUserFile(ctx, gomock.AssignableToTypeOf(&models.UserFile{})).
				Return(nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When UnshareFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				DeleteUserFile(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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

		Convey("When UnshareFile fails to delete the user file record", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				DeleteUserFile(ctx, testRecipientUserID.String(), testFileID.String()).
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

			mockUserFileRepo.EXPECT().
				DeleteUserFile(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(false, nil)

			Convey("Then the correct error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrFileNotSharedWithUser)
			})
		})

		Convey("When UnshareFile fails to create the file audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockUserFileRepo.EXPECT().
				DeleteUserFile(ctx, testRecipientUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.UnshareFile(ctx, testUserID, testFileID, testRecipientUserID)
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When DeleteFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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

		Convey("When DeleteFile fails to create the file audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				DeleteFile(ctx, testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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
		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName)

		Convey("When RestoreFile is called with valid parameters", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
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

		Convey("When RestoreFile fails to create the file audit log event", func() {
			mockFileRepo.EXPECT().
				CheckUserOwnsFile(ctx, testUserID.String(), testFileID.String()).
				Return(true, nil)

			mockFileRepo.EXPECT().
				RestoreFile(ctx, testFileID.String()).
				Return(true, nil)

			mockFileAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.FileAuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := fileService.RestoreFile(ctx, testUserID, testFileID)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}
