package models

// APIError represents a structured error for API responses
type APIError struct {
	Code        Code    `json:"code"`
	Description string  `json:"description"`
	Source      *Source `json:"source,omitempty"`
}

type Code string

// Enum for API error codes
const (
	CodeBadRequest            Code = "bad_request"
	CodeUnauthorized          Code = "unauthorized"
	CodeForbidden             Code = "forbidden"
	CodeNotFound              Code = "not_found"
	CodeConflict              Code = "conflict"
	CodeRequestEntityTooLarge Code = "request_entity_too_large"
	CodeUnprocessableEntity   Code = "unprocessable_entity"
	CodeInternalError         Code = "internal_error"
)

type SourceType string

// Enum for APIError source types
const (
	SourceTypeField  SourceType = "field"
	SourceTypeParam  SourceType = "parameter"
	SourceTypeHeader SourceType = "header"
)

// Source represents where the error came from
type Source struct {
	Type SourceType `json:"type"`
	Name string     `json:"name"`
}

// NewAPIError creates a new APIError instance
func NewAPIError(code Code, description string, source *Source) *APIError {
	return &APIError{
		Code:        code,
		Description: description,
		Source:      source,
	}
}

func NewFieldSource(name string) *Source {
	return &Source{
		Type: SourceTypeField,
		Name: name,
	}
}

func NewParamSource(name string) *Source {
	return &Source{
		Type: SourceTypeParam,
		Name: name,
	}
}

func NewHeaderSource(name string) *Source {
	return &Source{
		Type: SourceTypeHeader,
		Name: name,
	}
}
