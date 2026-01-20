package dto

/*
Equivalent to Spring Data:
Page<AdminAuditLog>
*/
type PaginationResult[T any] struct {
	Data        []T   `json:"data"`
	CurrentPage int   `json:"currentPage"`
	TotalCount  int64 `json:"totalCount"`
	TotalPages  int   `json:"totalPages"`
}
