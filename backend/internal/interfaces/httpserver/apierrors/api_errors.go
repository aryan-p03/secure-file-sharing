package apierrors

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/domain/models"

	"go.uber.org/zap"
)

func NewInternalServerError() *models.APIError {
	return models.NewAPIError(
		models.CodeInternalError,
		"An internal server error occurred",
		nil,
	)
}

// getStatusCodeFromAPIErrorCode maps an APIError.Code to an HTTP status code
func getStatusCodeFromAPIErrorCode(code models.Code) int {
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
	case models.CodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// getAPIErrorFromDomainError maps a domain error to an APIError
func getAPIErrorFromDomainError(err error) *models.APIError {
	switch err {
	case domainerrors.ErrInvalidRequestBody:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrUnauthorized:
		return models.NewAPIError(models.CodeUnauthorized, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrUsernameAlreadyExists:
		return models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(err), models.NewFieldSource("/username"))
	case domainerrors.ErrUsernameNotFound:
		return models.NewAPIError(models.CodeNotFound, domainerrors.GetErrorDescription(err), models.NewFieldSource("/username"))
	case domainerrors.ErrUsernameFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/username"))
	case domainerrors.ErrEmailAlreadyInUse:
		return models.NewAPIError(models.CodeConflict, domainerrors.GetErrorDescription(err), models.NewFieldSource("/email"))
	case domainerrors.ErrEmailFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/email"))
	case domainerrors.ErrPasswordIncorrect:
		return models.NewAPIError(models.CodeUnauthorized, domainerrors.GetErrorDescription(err), models.NewFieldSource("/password"))
	case domainerrors.ErrPasswordFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/password"))
	case domainerrors.ErrPublicKeyFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/publicKey"))
	case domainerrors.ErrEncryptedPrivateKeyFormatInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/encryptedPrivateKey"))
	case domainerrors.ErrFileSizeTooLarge:
		return models.NewAPIError(models.CodeRequestEntityTooLarge, domainerrors.GetErrorDescription(err), models.NewFieldSource("/file"))
	case domainerrors.ErrFileMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/file"))
	case domainerrors.ErrEncryptedFileNameMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/encrypted_file_name"))
	case domainerrors.ErrEncryptedFileKeyMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/encrypted_file_key"))
	case domainerrors.ErrFileHashMissing:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewFieldSource("/file_hash"))
	case domainerrors.ErrFileAccessDenied:
		return models.NewAPIError(models.CodeForbidden, domainerrors.GetErrorDescription(err), nil)
	case domainerrors.ErrFileIDInvalid:
		return models.NewAPIError(models.CodeBadRequest, domainerrors.GetErrorDescription(err), models.NewParamSource("fileId"))
	default:
		return NewInternalServerError()
	}
}

// WriteErrorResponse converts a domain error to an API error and writes it to the HTTP response
func WriteErrorResponse(w http.ResponseWriter, err error, logger domain.Logger) {
	apiErr := getAPIErrorFromDomainError(err)
	statusCode := getStatusCodeFromAPIErrorCode(apiErr.Code)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if encodeErr := json.NewEncoder(w).Encode(apiErr); encodeErr != nil {
		logger.Error("failed to encode API error response", zap.Error(encodeErr), zap.Any("api_error", apiErr))
	}
}
