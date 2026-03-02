package dto

import (
	"time"

	"github.com/google/uuid"
)

type FileShareResponse struct {
	UserID   uuid.UUID `json:"userId"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	SharedAt time.Time `json:"sharedAt"`
}

type FileShareListResponse struct {
	Items      []*FileShareResponse `json:"items"`
	Pagination *PaginationResponse  `json:"pagination"`
}
