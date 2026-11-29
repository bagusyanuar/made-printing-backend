package response

// SuccessResponse is an OpenAPI schema helper for single-item or empty success responses
// matching runtime output of Success() (omits meta and error).
type SuccessResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"operation completed successfully"`
	Data    any    `json:"data"`
}

// PaginatedMeta is an OpenAPI schema helper for standard paginated responses without summary.
type PaginatedMeta struct {
	Pagination *PaginationMeta `json:"pagination"`
}

// PaginatedResponse is an OpenAPI schema helper for paginated list responses
// matching runtime output of SuccessWithMeta() without summary (omits summary and error).
type PaginatedResponse struct {
	Success bool           `json:"success" example:"true"`
	Message string         `json:"message" example:"items retrieved successfully"`
	Data    any            `json:"data"`
	Meta    *PaginatedMeta `json:"meta"`
}

// PaginatedSummaryResponse is an OpenAPI schema helper for paginated responses
// that attach aggregation metrics via Meta.WithSummary().
type PaginatedSummaryResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"items retrieved successfully"`
	Data    any    `json:"data"`
	Meta    *Meta  `json:"meta"`
}

// ErrorResponse is an OpenAPI schema helper for error responses
// matching runtime output of Fail() and FailWithDetails() (omits data and meta).
type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Error   *Error `json:"error"`
}
