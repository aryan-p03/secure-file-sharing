package models

import (
	"time"

	"github.com/google/uuid"
)

type SharedUser struct {
	UserID   uuid.UUID
	Username string
	Email    string
	SharedAt time.Time
}
