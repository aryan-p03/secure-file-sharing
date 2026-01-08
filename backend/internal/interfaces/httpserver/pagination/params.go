package pagination

import (
	"net/http"
	"secure-file-sharing/backend/internal/domain/domainerrors"
	"secure-file-sharing/backend/internal/interfaces/httpserver/dto"
	"strconv"
)

// Params represents pagination parameters
type Params struct {
	Page     int
	PageSize int
}

// GetParamsFromRequest extracts and validates pagination parameters from the HTTP request
func GetParamsFromRequest(r *http.Request) (*Params, error) {
	pageParam := r.URL.Query().Get(pageParamName)
	pageSizeParam := r.URL.Query().Get(pageSizeParamName)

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

// GetPaginationResponse constructs a PaginationResponse based on the given Params and total item count
func GetPaginationResponse(params *Params, totalCount int) *dto.PaginationResponse {
	totalPages := TotalPages(totalCount, params.PageSize)

	return &dto.PaginationResponse{
		Page:            params.Page,
		PageSize:        params.PageSize,
		TotalItems:      totalCount,
		TotalPages:      totalPages,
		HasNextPage:     HasNextPage(params.Page, totalPages),
		HasPreviousPage: HasPreviousPage(params.Page),
	}
}

func (p *Params) Offset() int {
	return (p.Page - 1) * p.PageSize
}
