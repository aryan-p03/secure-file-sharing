package domain

import (
	"context"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -package=mocks -destination=../mocks/user_repository_mock.go secure-file-sharing/backend/internal/domain UserRepository

type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
}
