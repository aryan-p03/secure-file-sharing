package domainerrors

import "errors"

// Domain-specific error definitions
var (
	ErrInvalidRequestBody = errors.New("invalid request body")

	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUsernameNotFound      = errors.New("username not found")
	ErrUsernameFormatInvalid = errors.New("username format is invalid")

	ErrEmailAlreadyInUse  = errors.New("email already in use")
	ErrEmailFormatInvalid = errors.New("email format is invalid")

	ErrPasswordIncorrect     = errors.New("incorrect password")
	ErrPasswordFormatInvalid = errors.New("password format is invalid")

	ErrPublicKeyFormatInvalid           = errors.New("public key format is invalid")
	ErrEncryptedPrivateKeyFormatInvalid = errors.New("encrypted private key format is invalid")
)

// Map of error descriptions
var errorDescriptions = map[error]string{
	ErrInvalidRequestBody: "The request body is invalid or malformed.",

	ErrUsernameAlreadyExists: "The username is already taken.",
	ErrUsernameNotFound:      "The username does not exist.",
	ErrUsernameFormatInvalid: "The username format is invalid. It must be 3-32 characters long and can only contain alphanumeric characters and underscores.",

	ErrEmailAlreadyInUse:  "The email address is already registered.",
	ErrEmailFormatInvalid: "The email format is invalid. Please provide a valid email address.",

	ErrPasswordIncorrect:     "The password provided is incorrect.",
	ErrPasswordFormatInvalid: "The password format is invalid. It must be at least 8 characters long and include at least one uppercase letter, one lowercase letter, one digit, and one special character.",

	ErrPublicKeyFormatInvalid:           "The public key format is invalid.",
	ErrEncryptedPrivateKeyFormatInvalid: "The encrypted private key format is invalid.",
}

// GetErrorDescription returns a human-readable description for a given error
func GetErrorDescription(err error) string {
	if description, exists := errorDescriptions[err]; exists {
		return description
	}
	return "An unknown error occurred."
}
