package apierrors

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/domain"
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
	case models.CodeNotFound:
		return http.StatusNotFound
	case models.CodeConflict:
		return http.StatusConflict
	case models.CodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// WriteAPIErrorResponse writes an APIError as a JSON HTTP response
func WriteAPIErrorResponse(logger domain.Logger, w http.ResponseWriter, apiErr *models.APIError) {
	statusCode := getStatusCodeFromAPIErrorCode(apiErr.Code)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if encodeErr := json.NewEncoder(w).Encode(apiErr); encodeErr != nil {
		logger.Error("failed to encode API error response", zap.Error(encodeErr), zap.Any("api_error", apiErr))
	}
}
