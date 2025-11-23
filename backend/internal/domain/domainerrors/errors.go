package domainerrors

import "errors"

// Domain-specific error definitions
var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrEmailAlreadyInUse     = errors.New("email already in use")

	ErrRecordNotFound = errors.New("record not found")
)

// Map of error descriptions
var errorDescriptions = map[error]string{
	ErrUsernameAlreadyExists: "The username is already taken.",
	ErrEmailAlreadyInUse:     "The email address is already registered.",
}

// GetErrorDescription returns a human-readable description for a given error
func GetErrorDescription(err error) string {
	if description, exists := errorDescriptions[err]; exists {
		return description
	}
	return "An unknown error occurred."
}
