package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	// DefaultLimit is the default number of items per page
	DefaultLimit = 20
	// MaxLimit is the maximum number of items per page
	MaxLimit = 100
	// MinLimit is the minimum number of items per page
	MinLimit = 1
)

// PaginationParams represents pagination query parameters
type PaginationParams struct {
	Limit  int
	Offset int
}

// ParsePaginationParams parses pagination parameters from query string
// Returns validated limit and offset with defaults applied
func ParsePaginationParams(c *gin.Context) PaginationParams {
	limitStr := c.DefaultQuery("limit", strconv.Itoa(DefaultLimit))
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < MinLimit || limit > MaxLimit {
		limit = DefaultLimit
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	return PaginationParams{
		Limit:  limit,
		Offset: offset,
	}
}
