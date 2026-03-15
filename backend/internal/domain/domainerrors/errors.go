package domainerrors

import "errors"

// Domain-specific error definitions
var (
	ErrInvalidRequestBody = errors.New("invalid request body")
	ErrUnauthorized       = errors.New("unauthorized access")

	ErrInvalidPageParam     = errors.New("invalid page parameter")
	ErrInvalidPageSizeParam = errors.New("invalid page size parameter")
	ErrInvalidScopeParam    = errors.New("invalid scope parameter")

	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUsernameNotFound      = errors.New("username not found")
	ErrUsernameFormatInvalid = errors.New("username format is invalid")

	ErrRecipientNotFound      = errors.New("recipient not found")
	ErrRecipientMissing       = errors.New("recipient user ID is missing")
	ErrRecipientUserIDInvalid = errors.New("invalid recipient user id")

	ErrEmailAlreadyInUse  = errors.New("email already in use")
	ErrEmailFormatInvalid = errors.New("email format is invalid")

	ErrPasswordIncorrect     = errors.New("incorrect password")
	ErrPasswordFormatInvalid = errors.New("password format is invalid")

	ErrPublicKeyFormatInvalid           = errors.New("public key format is invalid")
	ErrEncryptedPrivateKeyFormatInvalid = errors.New("encrypted private key format is invalid")
	ErrPrivateKeySaltMissing            = errors.New("private key salt is missing")
	ErrPrivateKeyIVMissing              = errors.New("private key IV is missing")

	ErrFileSizeTooLarge          = errors.New("file size exceeds the maximum allowed limit")
	ErrFileMissing               = errors.New("file is missing")
	ErrEncryptedFileNameMissing  = errors.New("encrypted file name is missing")
	ErrEncryptedFileKeyMissing   = errors.New("encrypted file key is missing")
	ErrFileHashMissing           = errors.New("file hash is missing")
	ErrFileAccessDenied          = errors.New("user does not have access to the requested file")
	ErrFileIDInvalid             = errors.New("invalid file Id")
	ErrCannotShareFileWithSelf   = errors.New("cannot share file with yourself")
	ErrFileAlreadySharedWithUser = errors.New("file already shared with user")
	ErrFileNotSharedWithUser     = errors.New("file is not shared with the specified user")
	ErrCannotUnshareFileWithSelf = errors.New("cannot unshare file with yourself")

	ErrEncryptedFolderNameMissing = errors.New("encrypted folder name is missing")
	ErrEncryptedFolderKeyMissing  = errors.New("encrypted folder key is missing")
	ErrFolderAccessDenied         = errors.New("user does not have access to the requested folder")
	ErrFolderNotFound             = errors.New("folder not found")
	ErrFolderIDInvalid            = errors.New("invalid folder id")
	ErrParentFolderNotFound       = errors.New("parent folder not found")
	ErrParentFolderIDInvalid      = errors.New("invalid parent folder id")

	ErrUsersNotFound  = errors.New("no users found matching the search criteria")
	ErrUserIDNotFound = errors.New("user not found")
	ErrUserIDInvalid  = errors.New("invalid user id")

	// Errors for internal use (no descriptions or API exposure)
	ErrShareNotFound = errors.New("share record not found")
)

// Map of error descriptions
var errorDescriptions = map[error]string{
	ErrInvalidRequestBody: "The request body is invalid or malformed.",
	ErrUnauthorized:       "Authentication is required to access this resource.",

	ErrInvalidPageParam:     "The 'page' parameter must be a positive integer.",
	ErrInvalidPageSizeParam: "The 'pageSize' parameter must be a positive integer within the allowed range.",
	ErrInvalidScopeParam:    "The 'scope' parameter is invalid. Allowed values are 'owned', 'shared_with_me', 'shared_with_others' and 'deleted'.",

	ErrUsernameAlreadyExists: "The username is already taken.",
	ErrUsernameNotFound:      "The username does not exist.",
	ErrUsernameFormatInvalid: "The username format is invalid. It must be 3-32 characters long and can only contain alphanumeric characters and underscores.",

	ErrRecipientNotFound:      "The specified recipient user was not found.",
	ErrRecipientMissing:       "The recipient user ID is required.",
	ErrRecipientUserIDInvalid: "The provided recipient user ID is not valid.",

	ErrEmailAlreadyInUse:  "The email address is already registered.",
	ErrEmailFormatInvalid: "The email format is invalid. Please provide a valid email address.",

	ErrPasswordIncorrect:     "The password provided is incorrect.",
	ErrPasswordFormatInvalid: "The password format is invalid. It must be at least 8 characters long and include at least one uppercase letter, one lowercase letter, one digit, and one special character.",

	ErrPublicKeyFormatInvalid:           "The public key format is invalid.",
	ErrEncryptedPrivateKeyFormatInvalid: "The encrypted private key format is invalid.",
	ErrPrivateKeySaltMissing:            "The private key salt is required.",
	ErrPrivateKeyIVMissing:              "The private key IV is required.",

	ErrFileSizeTooLarge:          "The maximum allowed file size is 100 MB.",
	ErrFileMissing:               "No file was provided in the request.",
	ErrEncryptedFileNameMissing:  "The encrypted file name is required.",
	ErrEncryptedFileKeyMissing:   "The encrypted file key is required.",
	ErrFileHashMissing:           "The file hash is required.",
	ErrFileAccessDenied:          "You do not have permission to access this file.",
	ErrFileIDInvalid:             "The provided file Id is not valid.",
	ErrCannotShareFileWithSelf:   "You cannot share a file with yourself.",
	ErrFileAlreadySharedWithUser: "This file has already been shared with the specified user.",
	ErrFileNotSharedWithUser:     "This file is not shared with the specified user.",
	ErrCannotUnshareFileWithSelf: "You cannot unshare a file with yourself.",

	ErrEncryptedFolderNameMissing: "The encrypted folder name is required.",
	ErrEncryptedFolderKeyMissing:  "The encrypted folder key is required.",
	ErrFolderAccessDenied:         "You do not have permission to access this folder.",
	ErrFolderNotFound:             "The specified folder was not found.",
	ErrFolderIDInvalid:            "The provided folder Id is not valid.",
	ErrParentFolderNotFound:       "The specified parent folder was not found.",
	ErrParentFolderIDInvalid:      "The provided parent folder Id is not valid.",

	ErrUsersNotFound:  "No users were found matching the search criteria.",
	ErrUserIDNotFound: "The specified user ID was not found.",
	ErrUserIDInvalid:  "The provided user ID is not valid.",
}

// GetErrorDescription returns a human-readable description for a given error
func GetErrorDescription(err error) string {
	if description, exists := errorDescriptions[err]; exists {
		return description
	}
	return "An unknown error occurred."
}
