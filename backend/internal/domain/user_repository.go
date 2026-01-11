package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=user_repository.go -destination=../mocks/domain/user_repository_mock.go -package=domainmocks

type UserRepository interface {
	CheckUserIDExists(ctx context.Context, userID string) (bool, error)
	CheckUsernameExists(ctx context.Context, username string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
}
