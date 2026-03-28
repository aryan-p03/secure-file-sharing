package application

import (
	"context"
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
	testParentFolderID      = uuid.New()
	testEncryptedFolderName = "encrypted-folder-name"
	testEncryptedFolderKey  = "encrypted-folder-key"

	testFolder = &models.Folder{
		ID:                  uuid.New(),
		OwnerID:             testUserID,
		EncryptedFolderName: testEncryptedFolderName,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	testParentFolder = &models.Folder{
		ID:                  testParentFolderID,
		OwnerID:             testUserID,
		EncryptedFolderName: testEncryptedFolderName,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	testDeletedParentFolder = &models.Folder{
		ID:                  testParentFolderID,
		OwnerID:             testUserID,
		EncryptedFolderName: testEncryptedFolderName,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
		Deleted:             true,
	}

	testParentFolderOtherOwner = &models.Folder{
		ID:                  testParentFolderID,
		OwnerID:             uuid.New(),
		EncryptedFolderName: testEncryptedFolderName,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	testSharedFolder = &models.SharedFolder{
		Folder:       testFolder,
		EncryptedKey: testEncryptedFolderKey,
		SharedAt:     time.Now(),
	}
)

func TestFolderService_CreateFolder(t *testing.T) {
	Convey("Given a FolderService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)

		folderService := NewFolderService(mockFolderRepo, mockShareRepo, mockAuditLogRepo)

		Convey("When CreateFolder is called with valid parameters", func() {
			mockFolderRepo.EXPECT().
				CreateFolder(ctx, gomock.AssignableToTypeOf(&models.Folder{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the folder is created successfully", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, nil)
				So(err, ShouldBeNil)
				So(folder, ShouldNotBeNil)
				So(folder.OwnerID, ShouldEqual, testUserID)
				So(folder.EncryptedFolderName, ShouldEqual, testEncryptedFolderName)
				So(folder.ParentID, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with a valid parent folder", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testParentFolderID.String()).
				Return(testParentFolder, nil)

			mockFolderRepo.EXPECT().
				CreateFolder(ctx, gomock.AssignableToTypeOf(&models.Folder{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the folder is created successfully", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &testParentFolderID)
				So(err, ShouldBeNil)
				So(folder, ShouldNotBeNil)
			})
		})

		Convey("When CreateFolder is called with an empty encrypted name", func() {
			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, "", testEncryptedFolderKey, nil)
				So(err, ShouldEqual, domainerrors.ErrEncryptedFolderNameMissing)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with an empty encrypted key", func() {
			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, "", nil)
				So(err, ShouldEqual, domainerrors.ErrEncryptedFolderKeyMissing)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with an invalid parent ID", func() {
			invalidParentID := uuid.Nil

			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &invalidParentID)
				So(err, ShouldEqual, domainerrors.ErrParentFolderIDInvalid)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with a parent folder that does not exist", func() {
			unknownParentID := uuid.New()
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, unknownParentID.String()).
				Return(nil, domainerrors.ErrFolderNotFound)

			Convey("Then a parent folder not found error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &unknownParentID)
				So(err, ShouldEqual, domainerrors.ErrParentFolderNotFound)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with a parent folder and GetFolderByID returns an unexpected error", func() {
			unknownParentID := uuid.New()
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, unknownParentID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &unknownParentID)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with a deleted parent folder", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testParentFolderID.String()).
				Return(testDeletedParentFolder, nil)

			Convey("Then a parent folder not found error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &testParentFolderID)
				So(err, ShouldEqual, domainerrors.ErrParentFolderNotFound)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder is called with a parent folder owned by another user", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testParentFolderID.String()).
				Return(testParentFolderOtherOwner, nil)

			Convey("Then a parent folder not found error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, &testParentFolderID)
				So(err, ShouldEqual, domainerrors.ErrParentFolderNotFound)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder fails to create the folder record", func() {
			mockFolderRepo.EXPECT().
				CreateFolder(ctx, gomock.AssignableToTypeOf(&models.Folder{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, nil)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder fails to create the share record", func() {
			mockFolderRepo.EXPECT().
				CreateFolder(ctx, gomock.AssignableToTypeOf(&models.Folder{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, nil)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(folder, ShouldBeNil)
			})
		})

		Convey("When CreateFolder fails to create the audit log event", func() {
			mockFolderRepo.EXPECT().
				CreateFolder(ctx, gomock.AssignableToTypeOf(&models.Folder{})).
				Return(nil)

			mockShareRepo.EXPECT().
				CreateShare(ctx, gomock.AssignableToTypeOf(&models.Share{})).
				Return(nil)

			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				folder, err := folderService.CreateFolder(ctx, testUserID, testEncryptedFolderName, testEncryptedFolderKey, nil)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(folder, ShouldBeNil)
			})
		})
	})
}

func TestFolderService_GetFolders(t *testing.T) {
	Convey("Given a FolderService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)

		folderService := NewFolderService(mockFolderRepo, mockShareRepo, mockAuditLogRepo)

		Convey("When GetFolders is called with valid parameters", func() {
			parentID := testParentFolderID.String()
			mockShareRepo.EXPECT().
				GetSharedFolders(ctx, testUserID.String(), &parentID, models.ScopeOwned, 10, 0).
				Return([]*models.SharedFolder{testSharedFolder}, 1, nil)

			Convey("Then folders are returned", func() {
				folders, total, err := folderService.GetFolders(ctx, testUserID, &parentID, models.ScopeOwned, 10, 0)
				So(err, ShouldBeNil)
				So(total, ShouldEqual, 1)
				So(folders, ShouldResemble, []*models.SharedFolder{testSharedFolder})
			})
		})

		Convey("When GetFolders fails to retrieve shared folders", func() {
			parentID := testParentFolderID.String()
			mockShareRepo.EXPECT().
				GetSharedFolders(ctx, testUserID.String(), &parentID, models.ScopeOwned, 10, 0).
				Return(nil, 0, errExample)

			Convey("Then an error is returned", func() {
				folders, total, err := folderService.GetFolders(ctx, testUserID, &parentID, models.ScopeOwned, 10, 0)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(total, ShouldEqual, 0)
				So(folders, ShouldBeNil)
			})
		})
	})
}

func TestFolderService_GetFolder(t *testing.T) {
	Convey("Given a FolderService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)

		folderService := NewFolderService(mockFolderRepo, mockShareRepo, mockAuditLogRepo)

		Convey("When GetFolder is called with valid parameters", func() {
			mockShareRepo.EXPECT().
				GetSharedFolder(ctx, testUserID.String(), testFolder.ID.String()).
				Return(testSharedFolder, nil)

			Convey("Then the folder is returned", func() {
				folder, err := folderService.GetFolder(ctx, testUserID, testFolder.ID)
				So(err, ShouldBeNil)
				So(folder, ShouldResemble, testSharedFolder)
			})
		})

		Convey("When GetFolder returns not found", func() {
			mockShareRepo.EXPECT().
				GetSharedFolder(ctx, testUserID.String(), testFolder.ID.String()).
				Return(nil, domainerrors.ErrFolderNotFound)

			Convey("Then a not found error is returned", func() {
				folder, err := folderService.GetFolder(ctx, testUserID, testFolder.ID)
				So(err, ShouldEqual, domainerrors.ErrFolderNotFound)
				So(folder, ShouldBeNil)
			})
		})

		Convey("When GetFolder returns an error", func() {
			mockShareRepo.EXPECT().
				GetSharedFolder(ctx, testUserID.String(), testFolder.ID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				folder, err := folderService.GetFolder(ctx, testUserID, testFolder.ID)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
				So(folder, ShouldBeNil)
			})
		})
	})
}

func TestFolderService_RenameFolder(t *testing.T) {
	Convey("Given a FolderService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockFolderRepo := domainmocks.NewMockFolderRepository(ctrl)
		mockShareRepo := domainmocks.NewMockShareRepository(ctrl)
		mockAuditLogRepo := domainmocks.NewMockAuditLogRepository(ctrl)

		folderService := NewFolderService(mockFolderRepo, mockShareRepo, mockAuditLogRepo)
		encryptedFolderName := "enc-new-folder"
		deletedFolder := &models.Folder{
			ID:                  testFolder.ID,
			OwnerID:             testUserID,
			EncryptedFolderName: testEncryptedFolderName,
			Deleted:             true,
		}

		Convey("When RenameFolder is called with valid parameters", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(testFolder, nil)
			mockFolderRepo.EXPECT().
				UpdateEncryptedFolderName(ctx, testFolder.ID.String(), encryptedFolderName).
				Return(true, nil)
			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(nil)

			Convey("Then the folder is renamed successfully", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldBeNil)
			})
		})

		Convey("When RenameFolder is called with an empty encrypted folder name", func() {
			Convey("Then an encrypted folder name missing error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, "")
				So(err, ShouldEqual, domainerrors.ErrEncryptedFolderNameMissing)
			})
		})

		Convey("When RenameFolder is called for a folder that does not exist", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(nil, domainerrors.ErrFolderNotFound)

			Convey("Then a folder not found error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldEqual, domainerrors.ErrFolderNotFound)
			})
		})

		Convey("When RenameFolder fails to get the folder", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(nil, errExample)

			Convey("Then an error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RenameFolder is called for a folder the user does not own", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(testParentFolderOtherOwner, nil)

			Convey("Then a folder access denied error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldEqual, domainerrors.ErrFolderAccessDenied)
			})
		})

		Convey("When RenameFolder is called for a deleted folder", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(deletedFolder, nil)

			Convey("Then a folder access denied error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldEqual, domainerrors.ErrFolderAccessDenied)
			})
		})

		Convey("When RenameFolder fails to update the encrypted folder name", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(testFolder, nil)
			mockFolderRepo.EXPECT().
				UpdateEncryptedFolderName(ctx, testFolder.ID.String(), encryptedFolderName).
				Return(false, errExample)

			Convey("Then an error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})

		Convey("When RenameFolder is called for a folder that is not updated", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(testFolder, nil)
			mockFolderRepo.EXPECT().
				UpdateEncryptedFolderName(ctx, testFolder.ID.String(), encryptedFolderName).
				Return(false, nil)

			Convey("Then a folder access denied error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldEqual, domainerrors.ErrFolderAccessDenied)
			})
		})

		Convey("When RenameFolder fails to create the audit log event", func() {
			mockFolderRepo.EXPECT().
				GetFolderByID(ctx, testFolder.ID.String()).
				Return(testFolder, nil)
			mockFolderRepo.EXPECT().
				UpdateEncryptedFolderName(ctx, testFolder.ID.String(), encryptedFolderName).
				Return(true, nil)
			mockAuditLogRepo.EXPECT().
				CreateEvent(ctx, gomock.AssignableToTypeOf(&models.AuditLog{})).
				Return(errExample)

			Convey("Then an error is returned", func() {
				err := folderService.RenameFolder(ctx, testUserID, testFolder.ID, encryptedFolderName)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, errExample.Error())
			})
		})
	})
}
