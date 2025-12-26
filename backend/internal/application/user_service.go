package application

import (
	"context"
	"secure-file-sharing/backend/internal/application/validation"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

//go:generate mockgen -source=user_service.go -destination=../mocks/application/user_service_mock.go -package=applicationmocks

// UserService defines the interface for user-related operations
type UserService interface {
	RegisterUser(ctx context.Context, username, email, plaintextPassword, publicKey, encryptedPrivateKey string) (*models.User, error)
	LoginUser(ctx context.Context, username, plaintextPassword string) (*models.User, error)
}

// userService provides user related operations
type userService struct {
	userRepo domain.UserRepository
	hasher   domain.Hasher
	logger   domain.Logger
}

// NewUserService creates a new instance of userService
func NewUserService(userRepo domain.UserRepository, hasher domain.Hasher, logger domain.Logger) *userService {
	return &userService{
		userRepo: userRepo,
		hasher:   hasher,
		logger:   logger,
	}
}

// RegisterUser registers a new user with the provided details
func (s *userService) RegisterUser(ctx context.Context, username, email, plaintextPassword, publicKey, encryptedPrivateKey string) (*models.User, error) {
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

	usernameExists, err := s.userRepo.CheckUsernameExists(ctx, username)
	if err != nil {
		s.logger.Error("failed to check if username exists", zap.Error(err))
		return nil, err
	}
	if usernameExists {
		return nil, domainerrors.ErrUsernameAlreadyExists
	}

	emailExists, err := s.userRepo.CheckEmailExists(ctx, email)
	if err != nil {
		s.logger.Error("failed to check if email exists", zap.Error(err))
		return nil, err
	}
	if emailExists {
		return nil, domainerrors.ErrEmailAlreadyInUse
	}

	hashedPassword, err := s.hasher.Hash(plaintextPassword)
	if err != nil {
		s.logger.Error("failed to hash password", zap.Error(err))
		return nil, err
	}

	// Created_At will be set when inserting into the database
	user := &models.User{
		ID:                  uuid.New(),
		Username:            username,
		Email:               email,
		PasswordHash:        hashedPassword,
		PublicKey:           publicKey,
		EncryptedPrivateKey: encryptedPrivateKey,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, err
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
		s.logger.Error("failed to get user by username", zap.Error(err))
		return nil, err
	}

	match, err := s.hasher.Verify(plaintextPassword, user.PasswordHash)
	if err != nil {
		s.logger.Error("failed to verify password", zap.Error(err))
		return nil, err
	}
	if !match {
		return nil, domainerrors.ErrPasswordIncorrect
	}

	return user, nil
}
