package pagination

import (
	"net/http"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Params represents pagination parameters
type Params struct {
	Page     int
	PageSize int
}

// GetParamsFromRequest extracts and validates pagination parameters from the HTTP request
func GetParamsFromRequest(r *http.Request) (*Params, error) {
	pageParam := chi.URLParam(r, pageParamName)
	pageSizeParam := chi.URLParam(r, pageSizeParamName)

	page := DefaultPage
	pageSize := DefaultPageSize

	if pageParam != "" {
		p, err := strconv.Atoi(pageParam)
		if err != nil || p < 1 {
			return nil, domainerrors.ErrInvalidPageParam
		}
		page = p
	}

	if pageSizeParam != "" {
		ps, err := strconv.Atoi(pageSizeParam)
		if err != nil || ps < 1 || ps > MaxPageSize {
			return nil, domainerrors.ErrInvalidPageSizeParam
		}
		pageSize = ps
	}

	return &Params{
		Page:     page,
		PageSize: pageSize,
	}, nil
}
