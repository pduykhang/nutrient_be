# Pagination System

This document describes the reusable pagination system implemented across the API.

## Overview

The pagination system provides a consistent way to:
- Return paginated data with metadata
- Include total count based on query filters
- Support limit/offset pagination
- Calculate page numbers and navigation info

## Components

### 1. Pagination Response Structure

Located in `internal/dto/response/pagination.go`:

```go
type PaginationMeta struct {
    Total       int  // Total number of items matching the query
    Limit       int  // Number of items per page
    Offset      int  // Number of items skipped
    Page        int  // Current page number (1-based)
    TotalPages  int  // Total number of pages
    HasNext     bool // Whether there is a next page
    HasPrevious bool // Whether there is a previous page
}

type PaginatedResponse[T any] struct {
    Data    []T            // The actual data items
    Meta    PaginationMeta // Pagination metadata
    Message string         // Success message
}
```

### 2. Pagination Helper

Located in `internal/handler/middleware/pagination.go`:

```go
func ParsePaginationParams(c *gin.Context) PaginationParams
```

Parses and validates pagination query parameters:
- `limit`: Default 20, min 1, max 100
- `offset`: Default 0, min 0

## Usage Example

### Repository Layer

Add count methods to your repository interface:

```go
type MealTemplateRepository interface {
    GetByUser(ctx context.Context, userID primitive.ObjectID, mealType string, limit, offset int) ([]*domain.MealTemplate, error)
    CountByUser(ctx context.Context, userID primitive.ObjectID, mealType string) (int64, error)
}
```

Implement the count method:

```go
func (r *mealTemplateRepository) CountByUser(ctx context.Context, userID primitive.ObjectID, mealType string) (int64, error) {
    filter := bson.M{"userId": userID}
    if mealType != "" {
        filter["mealType"] = mealType
    }
    
    count, err := r.collection.CountDocuments(ctx, filter)
    if err != nil {
        return 0, fmt.Errorf("failed to count meal templates: %w", err)
    }
    
    return count, nil
}
```

### Service Layer

Create a result type and update your list method:

```go
type ListTemplatesResult struct {
    Templates []*domain.MealTemplate
    Total     int64
}

func (s *MealService) ListTemplates(ctx context.Context, userID string, mealType string, limit, offset int) (*ListTemplatesResult, error) {
    // Convert userID...
    
    // Fetch templates and count in parallel for better performance
    templatesChan := make(chan templatesResult, 1)
    countChan := make(chan countResult, 1)
    
    go func() {
        templates, err := s.mealTemplateRepo.GetByUser(ctx, userIDObj, mealType, limit, offset)
        templatesChan <- templatesResult{templates: templates, err: err}
    }()
    
    go func() {
        count, err := s.mealTemplateRepo.CountByUser(ctx, userIDObj, mealType)
        countChan <- countResult{count: count, err: err}
    }()
    
    // Wait for both results...
    
    return &ListTemplatesResult{
        Templates: templatesRes.templates,
        Total:     countRes.count,
    }, nil
}
```

### Handler Layer

Use the pagination helper and create paginated response:

```go
func (h *MealHandler) ListTemplates(c *gin.Context) {
    ctx := middleware.GetContext(c)
    
    // Get user ID...
    userIDStr, ok := h.getUserIDFromContext(c, ctx)
    if !ok {
        return
    }
    
    // Parse pagination parameters
    pagination := middleware.ParsePaginationParams(c)
    mealType := c.Query("mealType")
    
    // Call service
    result, err := h.mealService.ListTemplates(ctx, userIDStr, mealType, pagination.Limit, pagination.Offset)
    if h.handleServiceError(c, ctx, err, "list meal templates") {
        return
    }
    
    // Convert to response
    templateResponses := make([]response.MealTemplateResponse, len(result.Templates))
    for i, template := range result.Templates {
        templateResponses[i] = mealTemplateToResponse(template)
    }
    
    // Create paginated response
    paginatedResponse := response.NewPaginatedResponse(
        templateResponses,
        int(result.Total),
        pagination.Limit,
        pagination.Offset,
        "Meal templates listed successfully",
    )
    
    h.responseHelper.Success(c, paginatedResponse, "Meal templates listed successfully")
}
```

## API Response Format

### Request

```
GET /api/v1/meal-templates?limit=20&offset=0&mealType=breakfast
```

Query Parameters:
- `limit`: Number of items per page (default: 20, max: 100)
- `offset`: Number of items to skip (default: 0)
- Additional filters (e.g., `mealType`)

### Response

```json
{
  "data": [
    {
      "id": "507f1f77bcf86cd799439022",
      "name": "High Protein Breakfast",
      "mealType": "breakfast",
      // ... other fields
    }
  ],
  "meta": {
    "total": 45,
    "limit": 20,
    "offset": 0,
    "page": 1,
    "totalPages": 3,
    "hasNext": true,
    "hasPrevious": false
  },
  "message": "Meal templates listed successfully"
}
```

## Benefits

1. **Reusable**: The pagination system can be used across all list endpoints
2. **Consistent**: All paginated responses follow the same structure
3. **Performant**: Count queries run in parallel with data queries
4. **Flexible**: Works with any filter criteria
5. **Type-safe**: Uses Go generics for type safety

## Applying to Other Endpoints

To add pagination to other list endpoints:

1. Add `Count*` method to repository interface and implementation
2. Update service method to return result with total count
3. Use `middleware.ParsePaginationParams(c)` in handler
4. Use `response.NewPaginatedResponse()` to create response

Example endpoints that can use this:
- `/api/v1/foods/search`
- `/api/v1/meal-plans`
- `/api/v1/shopping-lists`
- Any other list endpoint

