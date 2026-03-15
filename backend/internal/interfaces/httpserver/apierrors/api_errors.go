package apierrors

import (
	"net/http"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"
)

func NewInternalServerError() *models.APIError {
	return models.NewAPIError(
		models.CodeInternalError,
		"An internal server error occurred",
		nil,
	)
}

// GetStatusCodeFromAPIErrorCode maps an APIError.Code to an HTTP status code
func GetStatusCodeFromAPIErrorCode(code models.Code) int {
	switch code {
	case models.CodeBadRequest:
		return http.StatusBadRequest
	case models.CodeUnauthorized:
		return http.StatusUnauthorized
	case models.CodeForbidden:
		return http.StatusForbidden
	case models.CodeNotFound:
		return http.StatusNotFound
	case models.CodeConflict:
		return http.StatusConflict
	case models.CodeRequestEntityTooLarge:
		return http.StatusRequestEntityTooLarge
	case models.CodeUnprocessableEntity:
		return http.StatusUnprocessableEntity
	case models.CodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// GetAPIErrorFromDomainError maps a domain error to an APIError
func GetAPIErrorFromDomainError(err error) *models.APIError {
	switch err {
	case domainerrors.ErrInvalidRequestBody:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrUnauthorized:
		return models.NewAPIError(models.CodeUnauthorized, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrInvalidPageParam:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("page"))
	case domainerrors.ErrInvalidPageSizeParam:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("pageSize"))
	case domainerrors.ErrInvalidScopeParam:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("scope"))
	case domainerrors.ErrUsernameAlreadyExists:
		return models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(err), models.NewFieldSource("username"))
	case domainerrors.ErrUsernameNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewFieldSource("username"))
	case domainerrors.ErrUsernameFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("username"))
	case domainerrors.ErrRecipientNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrRecipientMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrRecipientUserIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("recipientUserId"))
	case domainerrors.ErrEmailAlreadyInUse:
		return models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(err), models.NewFieldSource("email"))
	case domainerrors.ErrEmailFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("email"))
	case domainerrors.ErrPasswordIncorrect:
		return models.NewAPIError(models.CodeUnauthorized, domainerrors.GetErrorDescription(err), models.NewFieldSource("password"))
	case domainerrors.ErrPasswordFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("password"))
	case domainerrors.ErrPublicKeyFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("publicKey"))
	case domainerrors.ErrEncryptedPrivateKeyFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("encryptedPrivateKey"))
	case domainerrors.ErrPrivateKeySaltMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("privateKeySalt"))
	case domainerrors.ErrPrivateKeyIVMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("privateKeyIV"))
	case domainerrors.ErrFileSizeTooLarge:
		return models.NewAPIError(models.CodeRequestEntityTooLarge, domainerrors.GetErrorDescription(err), models.NewFieldSource("file"))
	case domainerrors.ErrFileMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("file"))
	case domainerrors.ErrEncryptedFileNameMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("encryptedFileName"))
	case domainerrors.ErrEncryptedFileKeyMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("encryptedFileKey"))
	case domainerrors.ErrFileHashMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("fileHash"))
	case domainerrors.ErrFileAccessDenied:
		return models.NewAPIError(models.CodeForbidden, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrFileIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("fileId"))
	case domainerrors.ErrCannotShareFileWithSelf:
		return models.NewAPIError(models.CodeUnprocessableEntity, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrFileAlreadySharedWithUser:
		return models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrFileNotSharedWithUser:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrCannotUnshareFileWithSelf:
		return models.NewAPIError(models.CodeUnprocessableEntity, domainerrors.GetErrorDescription(err), models.NewFieldSource("recipientUserId"))
	case domainerrors.ErrEncryptedFolderNameMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("encryptedFolderName"))
	case domainerrors.ErrEncryptedFolderKeyMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("encryptedFolderKey"))
	case domainerrors.ErrFolderAccessDenied:
		return models.NewAPIError(models.CodeForbidden, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrFolderNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewParamSource("folderId"))
	case domainerrors.ErrFolderIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("folderId"))
	case domainerrors.ErrParentFolderNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewFieldSource("parentId"))
	case domainerrors.ErrParentFolderIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("parentId"))
	case domainerrors.ErrUsersNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrUserIDNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewParamSource("userId"))
	case domainerrors.ErrUserIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("userId"))
	default:
		return NewInternalServerError()
	}
}
