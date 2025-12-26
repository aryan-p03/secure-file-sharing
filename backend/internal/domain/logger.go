package domain

import (
	"go.uber.org/zap"
)

//go:generate mockgen -source=logger.go -destination=../mocks/domain/logger_mock.go -package=domainmocks

type Logger interface {
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Fatal(msg string, fields ...zap.Field)
	Sync() error
}
