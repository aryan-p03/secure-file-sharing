package domain

import (
	"go.uber.org/zap"
)

//go:generate mockgen -package=mocks -destination=../mocks/logger_mock.go secure-file-sharing/backend/internal/domain Logger

type Logger interface {
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Fatal(msg string, fields ...zap.Field)
	Sync() error
}
