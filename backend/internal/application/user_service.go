package application

import (
	"context"
	"fmt"
	"secure-file-sharing/backend/internal/application/validation"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
)

//go:generate mockgen -source=user_service.go -destination=../mocks/application/user_service_mock.go -package=applicationmocks

// UserService defines the interface for user-related operations
type UserService interface {
	RegisterUser(ctx context.Context, username, email, plaintextPassword, publicKey, encryptedPrivateKey, privateKeySalt, privateKeyIV string) (*models.User, error)
	LoginUser(ctx context.Context, username, plaintextPassword string) (*models.User, error)
}

// userService provides user related operations
type userService struct {
	userRepo domain.UserRepository
	hasher   domain.Hasher
}

// NewUserService creates a new instance of userService
func NewUserService(userRepo domain.UserRepository, hasher domain.Hasher) UserService {
	return &userService{
		userRepo: userRepo,
		hasher:   hasher,
	}
}

// RegisterUser registers a new user with the provided details
func (s *userService) RegisterUser(ctx context.Context, username, email, plaintextPassword, publicKey, encryptedPrivateKey, privateKeySalt, privateKeyIV string) (*models.User, error) {
	if !validation.IsUsernameValid(username) {
		return nil, domainerrors.ErrUsernameFormatInvalid
	}

	if !validation.IsEmailValid(email) {
		return nil, domainerrors.ErrEmailFormatInvalid
	}

	if !validation.IsPasswordValid(plaintextPassword) {
		return nil, domainerrors.ErrPasswordFormatInvalid
	}

	if publicKey == "" {
		return nil, domainerrors.ErrPublicKeyFormatInvalid
	}

	if encryptedPrivateKey == "" {
		return nil, domainerrors.ErrEncryptedPrivateKeyFormatInvalid
	}

	if privateKeySalt == "" {
		return nil, domainerrors.ErrPrivateKeySaltMissing
	}

	if privateKeyIV == "" {
		return nil, domainerrors.ErrPrivateKeyIVMissing
	}

	usernameExists, err := s.userRepo.CheckUsernameExists(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to check if username exists: %w", err)
	}
	if usernameExists {
		return nil, domainerrors.ErrUsernameAlreadyExists
	}

	emailExists, err := s.userRepo.CheckEmailExists(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check if email exists: %w", err)
	}
	if emailExists {
		return nil, domainerrors.ErrEmailAlreadyInUse
	}

	hashedPassword, err := s.hasher.Hash(plaintextPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Created_At will be set when inserting into the database
	user := &models.User{
		ID:                  uuid.New(),
		Username:            username,
		Email:               email,
		PasswordHash:        hashedPassword,
		PublicKey:           publicKey,
		EncryptedPrivateKey: encryptedPrivateKey,
		PrivateKeySalt:      privateKeySalt,
		PrivateKeyIV:        privateKeyIV,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// LoginUser authenticates a user with the provided username and password
func (s *userService) LoginUser(ctx context.Context, username, plaintextPassword string) (*models.User, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, username)
	if err != nil {
		if err == domainerrors.ErrUsernameNotFound {
			return nil, err
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	match, err := s.hasher.Verify(plaintextPassword, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("failed to verify password: %w", err)
	}
	if !match {
		return nil, domainerrors.ErrPasswordIncorrect
	}

	return user, nil
}
