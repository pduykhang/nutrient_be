package response

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	Total       int  `json:"total"`       // Total number of items matching the query
	Limit       int  `json:"limit"`       // Number of items per page
	Offset      int  `json:"offset"`      // Number of items skipped
	Page        int  `json:"page"`        // Current page number (1-based)
	TotalPages  int  `json:"totalPages"`  // Total number of pages
	HasNext     bool `json:"hasNext"`     // Whether there is a next page
	HasPrevious bool `json:"hasPrevious"` // Whether there is a previous page
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse[T any] struct {
	Data    []T            `json:"data"`    // The actual data items
	Meta    PaginationMeta `json:"meta"`    // Pagination metadata
	Message string         `json:"message"` // Success message
}

// NewPaginatedResponse creates a new paginated response
func NewPaginatedResponse[T any](data []T, total, limit, offset int, message string) PaginatedResponse[T] {
	// Calculate page number (1-based)
	page := 1
	if limit > 0 {
		page = (offset / limit) + 1
	}

	// Calculate total pages
	totalPages := 0
	if limit > 0 {
		totalPages = (total + limit - 1) / limit // Ceiling division
	}

	// Determine if there are next/previous pages
	hasNext := offset+limit < total
	hasPrevious := offset > 0

	return PaginatedResponse[T]{
		Data: data,
		Meta: PaginationMeta{
			Total:       total,
			Limit:       limit,
			Offset:      offset,
			Page:        page,
			TotalPages:  totalPages,
			HasNext:     hasNext,
			HasPrevious: hasPrevious,
		},
		Message: message,
	}
}
