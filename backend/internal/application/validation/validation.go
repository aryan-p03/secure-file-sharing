package validation

import "regexp"

var (
	// 3–32 chars, alphanumeric + underscore only
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

	// email format validation, e.g., user@example.com
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	// min 8 chars, at least 1 uppercase, 1 lowercase, 1 digit, 1 special char
	passwordUpperRegex   = regexp.MustCompile(`[A-Z]`)
	passwordLowerRegex   = regexp.MustCompile(`[a-z]`)
	passwordDigitRegex   = regexp.MustCompile(`[0-9]`)
	passwordSpecialRegex = regexp.MustCompile(`[!@#\$%\^&\*\(\)_\-\+=\{\}\[\]\|:;"'<>,\.\?/\\]`)
)

func IsUsernameValid(username string) bool {
	return usernameRegex.MatchString(username)
}

func IsEmailValid(email string) bool {
	return emailRegex.MatchString(email)
}

func IsPasswordValid(password string) bool {
	if len(password) < 8 {
		return false
	}
	if !passwordUpperRegex.MatchString(password) {
		return false
	}
	if !passwordLowerRegex.MatchString(password) {
		return false
	}
	if !passwordDigitRegex.MatchString(password) {
		return false
	}
	if !passwordSpecialRegex.MatchString(password) {
		return false
	}
	return true
}
