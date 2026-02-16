package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	domainmocks "secure-file-sharing/backend/internal/mocks/domain"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

var (
	exampleUserID              = uuid.New()
	exampleUsername            = "testuser"
	exampleEmail               = "testuser@example.com"
	examplePassword            = "StrongP@ssw0rd!"
	exampleHashedPassword      = "hashedPassword"
	examplePublicKey           = "examplePublicKey"
	exampleEncryptedPrivateKey = "exampleEncryptedPrivateKey"
	examplePrivateKeySalt      = "examplePrivateKeySalt"
	examplePrivateKeyIV        = "examplePrivateKeyIV"

	now = time.Now()

	exampleUser = &models.User{
		ID:                  exampleUserID,
		Username:            exampleUsername,
		Email:               exampleEmail,
		PasswordHash:        exampleHashedPassword,
		CreatedAt:           now,
		PublicKey:           examplePublicKey,
		EncryptedPrivateKey: exampleEncryptedPrivateKey,
		PrivateKeySalt:      examplePrivateKeySalt,
		PrivateKeyIV:        examplePrivateKeyIV,
	}
)

func TestUserService_RegisterUser(t *testing.T) {
	Convey("Given a UserService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)

		userService := NewUserService(mockUserRepo, mockHasher)

		Convey("When registering a user with valid details", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, exampleEmail).Return(false, nil)
			mockHasher.EXPECT().Hash(examplePassword).Return(exampleHashedPassword, nil)
			mockUserRepo.EXPECT().CreateUser(ctx, gomock.AssignableToTypeOf(&models.User{})).
				DoAndReturn(func(ctx context.Context, user *models.User) error {
					user.CreatedAt = now
					return nil
				})

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the user should be created successfully", func() {
				So(err, ShouldBeNil)
				So(user, ShouldNotBeNil)
				So(user.ID.String(), ShouldNotBeEmpty)
				So(user.Username, ShouldEqual, exampleUsername)
				So(user.Email, ShouldEqual, exampleEmail)
				So(user.PasswordHash, ShouldEqual, exampleHashedPassword)
				So(user.CreatedAt, ShouldEqual, now)
				So(user.PublicKey, ShouldEqual, examplePublicKey)
				So(user.EncryptedPrivateKey, ShouldEqual, exampleEncryptedPrivateKey)
				So(user.PrivateKeySalt, ShouldEqual, examplePrivateKeySalt)
				So(user.PrivateKeyIV, ShouldEqual, examplePrivateKeyIV)
			})
		})

		Convey("When registering a user with an invalid username format", func() {
			user, err := userService.RegisterUser(ctx, "ab", exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrUsernameFormatInvalid)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an invalid email format", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, "invalid-email", examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrEmailFormatInvalid)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an invalid password format", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, "weakpass", examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrPasswordFormatInvalid)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an invalid public key format", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, "", exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrPublicKeyFormatInvalid)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an invalid encrypted private key format", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, "", examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrEncryptedPrivateKeyFormatInvalid)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with a missing private key salt", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, "", examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrPrivateKeySaltMissing)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with a missing private key IV", func() {
			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, "")

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrPrivateKeyIVMissing)
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an existing username", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(true, nil)

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrUsernameAlreadyExists)
				So(user, ShouldBeNil)
			})
		})

		Convey("When the user repository fails to check username exists", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, errors.New("database error"))

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(user, ShouldBeNil)
			})
		})

		Convey("When registering a user with an existing email", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, exampleEmail).Return(true, nil)

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrEmailAlreadyInUse)
				So(user, ShouldBeNil)
			})
		})

		Convey("When the user repository fails to check email exists", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, exampleEmail).Return(false, errors.New("database error"))

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(user, ShouldBeNil)
			})
		})

		Convey("When the hasher fails to hash the password", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, exampleEmail).Return(false, nil)
			mockHasher.EXPECT().Hash(examplePassword).Return("", errors.New("something went wrong"))

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "something went wrong")
				So(user, ShouldBeNil)
			})
		})

		Convey("When the user repository fails to create the user", func() {
			mockUserRepo.EXPECT().CheckUsernameExists(ctx, exampleUsername).Return(false, nil)
			mockUserRepo.EXPECT().CheckEmailExists(ctx, exampleEmail).Return(false, nil)
			mockHasher.EXPECT().Hash(examplePassword).Return(exampleHashedPassword, nil)
			mockUserRepo.EXPECT().CreateUser(ctx, gomock.AssignableToTypeOf(&models.User{})).Return(errors.New("database error"))

			user, err := userService.RegisterUser(ctx, exampleUsername, exampleEmail, examplePassword, examplePublicKey, exampleEncryptedPrivateKey, examplePrivateKeySalt, examplePrivateKeyIV)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(user, ShouldBeNil)
			})
		})
	})
}

func TestUserService_LoginUser(t *testing.T) {
	Convey("Given a UserService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)

		userService := NewUserService(mockUserRepo, mockHasher)

		Convey("When logging in with valid credentials", func() {
			mockUserRepo.EXPECT().GetUserByUsername(ctx, exampleUsername).Return(exampleUser, nil)
			mockHasher.EXPECT().Verify(examplePassword, exampleHashedPassword).Return(true, nil)

			user, err := userService.LoginUser(ctx, exampleUsername, examplePassword)

			Convey("Then the user should be authenticated successfully", func() {
				So(err, ShouldBeNil)
				So(user, ShouldEqual, exampleUser)
			})
		})

		Convey("When logging in with a non-existent username", func() {
			mockUserRepo.EXPECT().GetUserByUsername(ctx, exampleUsername).Return(nil, domainerrors.ErrUsernameNotFound)

			user, err := userService.LoginUser(ctx, exampleUsername, examplePassword)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrUsernameNotFound)
				So(user, ShouldBeNil)
			})
		})

		Convey("When the user repository fails to get the user", func() {
			mockUserRepo.EXPECT().GetUserByUsername(ctx, exampleUsername).Return(nil, errors.New("database error"))

			user, err := userService.LoginUser(ctx, exampleUsername, examplePassword)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(user, ShouldBeNil)
			})
		})

		Convey("When the password verification fails", func() {
			mockUserRepo.EXPECT().GetUserByUsername(ctx, exampleUsername).Return(exampleUser, nil)
			mockHasher.EXPECT().Verify(examplePassword, exampleHashedPassword).Return(false, nil)

			user, err := userService.LoginUser(ctx, exampleUsername, examplePassword)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrPasswordIncorrect)
				So(user, ShouldBeNil)
			})
		})

		Convey("When the hasher fails to verify the password", func() {
			mockUserRepo.EXPECT().GetUserByUsername(ctx, exampleUsername).Return(exampleUser, nil)
			mockHasher.EXPECT().Verify(examplePassword, exampleHashedPassword).Return(false, errors.New("something went wrong"))

			user, err := userService.LoginUser(ctx, exampleUsername, examplePassword)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "something went wrong")
				So(user, ShouldBeNil)
			})
		})
	})
}

func TestUserService_GetUsers(t *testing.T) {
	Convey("Given a UserService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)

		userService := NewUserService(mockUserRepo, mockHasher)

		Convey("When searching for users with valid criteria", func() {
			exampleUserSearchResponse := []*dto.UserSearchResponse{
				{
					UserID:   exampleUserID.String(),
					Username: exampleUsername,
					Email:    exampleEmail,
				},
			}
			mockUserRepo.EXPECT().SearchUsers(ctx, exampleUserID.String(), "user", 10, 0).Return(exampleUserSearchResponse, 1, nil)

			users, totalCount, err := userService.GetUsers(ctx, exampleUserID.String(), "user", 10, 0)

			Convey("Then the users should be returned successfully", func() {
				So(err, ShouldBeNil)
				So(users, ShouldResemble, exampleUserSearchResponse)
				So(totalCount, ShouldEqual, 1)
			})
		})

		Convey("When the user repository fails to search users", func() {
			mockUserRepo.EXPECT().SearchUsers(ctx, exampleUserID.String(), "user", 10, 0).Return(nil, 0, errors.New("database error"))

			users, totalCount, err := userService.GetUsers(ctx, exampleUserID.String(), "user", 10, 0)

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(users, ShouldBeNil)
				So(totalCount, ShouldEqual, 0)
			})
		})

		Convey("When no users are found matching the search criteria", func() {
			mockUserRepo.EXPECT().SearchUsers(ctx, exampleUserID.String(), "nonexistent", 10, 0).Return(nil, 0, nil)

			users, totalCount, err := userService.GetUsers(ctx, exampleUserID.String(), "nonexistent", 10, 0)

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrUsersNotFound)
				So(users, ShouldResemble, []*dto.UserSearchResponse{})
				So(totalCount, ShouldEqual, 0)
			})
		})
	})
}

func TestUserService_GetUserPublicKey(t *testing.T) {
	Convey("Given a UserService with mocked dependencies", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()

		mockUserRepo := domainmocks.NewMockUserRepository(ctrl)
		mockHasher := domainmocks.NewMockHasher(ctrl)

		userService := NewUserService(mockUserRepo, mockHasher)

		Convey("When retrieving a user's public key with a valid user ID", func() {
			examplePublicKeyResponse := &dto.UserPublicKeyResponse{
				UserID:    exampleUserID.String(),
				PublicKey: examplePublicKey,
			}
			mockUserRepo.EXPECT().GetUserPublicKey(ctx, exampleUserID.String()).Return(examplePublicKeyResponse, nil)

			publicKeyResponse, err := userService.GetUserPublicKey(ctx, exampleUserID.String())

			Convey("Then the public key should be returned successfully", func() {
				So(err, ShouldBeNil)
				So(publicKeyResponse, ShouldResemble, examplePublicKeyResponse)
			})
		})

		Convey("When the userID does not exist", func() {
			mockUserRepo.EXPECT().GetUserPublicKey(ctx, exampleUserID.String()).Return(nil, domainerrors.ErrUserIDNotFound)

			publicKeyResponse, err := userService.GetUserPublicKey(ctx, exampleUserID.String())

			Convey("Then the correct error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, domainerrors.ErrUserIDNotFound)
				So(publicKeyResponse, ShouldBeNil)
			})
		})

		Convey("When the user repository fails to get the user's public key", func() {
			mockUserRepo.EXPECT().GetUserPublicKey(ctx, exampleUserID.String()).Return(nil, errors.New("database error"))

			publicKeyResponse, err := userService.GetUserPublicKey(ctx, exampleUserID.String())

			Convey("Then an error should be returned", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "database error")
				So(publicKeyResponse, ShouldBeNil)
			})
		})
	})
}
