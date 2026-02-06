package dto

type RegisterRequest struct {
	Username            string `json:"username"`
	Email               string `json:"email"`
	Password            string `json:"password"`
	PublicKey           string `json:"publicKey"`
	EncryptedPrivateKey string `json:"encryptedPrivateKey"`
	PrivateKeySalt      string `json:"privateKeySalt"`
	PrivateKeyIV        string `json:"privateKeyIV"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type MeResponse struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type AuthResponse struct {
	User   MeResponse         `json:"user"`
	Crypto AuthCryptoResponse `json:"crypto"`
}

type AuthCryptoResponse struct {
	PublicKey           string `json:"publicKey"`
	EncryptedPrivateKey string `json:"encryptedPrivateKey"`
	PrivateKeySalt      string `json:"privateKeySalt"`
	PrivateKeyIV        string `json:"privateKeyIV"`
}
