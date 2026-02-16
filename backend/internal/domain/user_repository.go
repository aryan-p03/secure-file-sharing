package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
)

//go:generate mockgen -source=user_repository.go -destination=../mocks/domain/user_repository_mock.go -package=domainmocks

type UserRepository interface {
	CheckUserIDExists(ctx context.Context, userID string) (bool, error)
	CheckUsernameExists(ctx context.Context, username string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	SearchUsers(ctx context.Context, id, search string, limit, offset int) ([]*dto.UserSearchResponse, int, error)
	GetUserPublicKey(ctx context.Context, userID string) (*dto.UserPublicKeyResponse, error)
}
