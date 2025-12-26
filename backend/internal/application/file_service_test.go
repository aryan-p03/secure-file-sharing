package application

import (
	"bytes"
	"context"
	"errors"
	"secure-file-sharing/backend/internal/domain/models"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	testUserID            = uuid.New()
	testFilesBucketName   = "test-files-bucket"
	testEncryptedFileName = "encrypted_test_file.txt"
	testEncryptedFileKey  = "encrypted_file_key"
	testFileHash          = "test_file_hash"
	testFileSize          = int64(1024) // 1 KB
	testFileReader        = bytes.NewReader(make([]byte, int(testFileSize)))

	errExample = errors.New("example error")
)

func TestFileService_UploadFile(t *testing.T) {
	Convey("Given a FileService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFileRepo := domainmocks.NewMockFileRepository(ctrl)
		mockUserFileRepo := domainmocks.NewMockUserFileRepository(ctrl)
		mockFileAuditLogRepo := domainmocks.NewMockFileAuditLogRepository(ctrl)
		mockFileStorage := domainmocks.NewMockFileStorage(ctrl)
		mockLogger := domainmocks.NewMockLogger(ctrl)

		fileService := NewFileService(mockFileRepo, mockUserFileRepo, mockFileAuditLogRepo, mockFileStorage, testFilesBucketName, mockLogger)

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

			mockLogger.EXPECT().
				Error("failed to upload file to storage", gomock.Any()).
				Return()

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, errExample)
			})
		})

		Convey("When UploadFile fails to create the file record", func() {
			mockFileStorage.EXPECT().
				UploadFile(ctx, testFilesBucketName, gomock.AssignableToTypeOf(""), testFileReader, testFileSize).
				Return(nil)

			mockFileRepo.EXPECT().
				CreateFile(ctx, gomock.AssignableToTypeOf(&models.File{})).
				Return(errExample)

			mockLogger.EXPECT().
				Error("failed to create file record", gomock.Any()).
				Return()

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, errExample)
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

			mockLogger.EXPECT().
				Error("failed to create user file record", gomock.Any()).
				Return()

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, errExample)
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

			mockLogger.EXPECT().
				Error("failed to create file audit log event", gomock.Any()).
				Return()

			Convey("Then an error is returned", func() {
				err := fileService.UploadFile(ctx, testUserID, testEncryptedFileName, testEncryptedFileKey, testFileHash, testFileSize, testFileReader)
				So(err, ShouldEqual, errExample)
			})
		})
	})
}
