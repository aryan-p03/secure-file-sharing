package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -package=mocks -destination=../mocks/user_repository_mock.go secure-file-sharing/backend/internal/domain UserRepository

type UserRepository interface {
	CheckUsernameExists(ctx context.Context, username string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
}
