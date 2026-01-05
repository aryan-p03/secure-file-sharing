package pagination

func TotalPages(totalItems, pageSize int) int {
	if totalItems == 0 {
		return 1
	}
	return (totalItems + pageSize - 1) / pageSize
}

func HasNextPage(currentPage, totalPages int) bool {
	return currentPage < totalPages
}

func HasPreviousPage(currentPage int) bool {
	return currentPage > 1
}
