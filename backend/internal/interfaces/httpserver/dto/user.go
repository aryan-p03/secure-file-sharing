package dto

type UserSearchResponse struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type UserSearchListResponse struct {
	Items      []*UserSearchResponse `json:"items"`
	Pagination *PaginationResponse   `json:"pagination"`
}

type UserPublicKeyResponse struct {
	UserID    string `json:"userId"`
	PublicKey string `json:"publicKey"`
}
