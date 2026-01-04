package response

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/interfaces/httpserver/apierrors"

	"go.uber.org/zap"
)

// WriteJSONResponse writes a JSON response to the http.ResponseWriter
func WriteJSONResponse(w http.ResponseWriter, statusCode int, body any, logger domain.Logger) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("failed to write JSON response", zap.Error(err))
	}
}

// WriteErrorResponse converts a domain error to an API error and writes it to the HTTP response
func WriteErrorResponse(w http.ResponseWriter, err error, logger domain.Logger) {
	apiErr := apierrors.GetAPIErrorFromDomainError(err)
	statusCode := apierrors.GetStatusCodeFromAPIErrorCode(apiErr.Code)
	WriteJSONResponse(w, statusCode, apiErr, logger)
}
