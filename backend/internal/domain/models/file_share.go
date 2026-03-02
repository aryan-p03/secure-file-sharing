package models

import (
	"time"

	"github.com/google/uuid"
)

type FileShare struct {
	UserID   uuid.UUID
	Username string
	Email    string
	SharedAt time.Time
}
