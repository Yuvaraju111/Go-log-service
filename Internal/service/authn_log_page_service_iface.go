package service

import (
	"go-log-service/internal/dto"
	"go-log-service/internal/model"
)

type AuthnLogPageService interface {
	MatchFilters(
		pageDTO dto.PageDto,
		page int,
		perPage int,
	) (*dto.PaginationResult[model.ServiceAuditLog], error)
}
