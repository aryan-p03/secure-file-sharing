package logger

import (
	"go.uber.org/zap"
)

// NewZapLogger initializes and returns a new Zap logger instance
func NewZapLogger() (*zap.Logger, error) {
	return zap.NewProduction()
}
