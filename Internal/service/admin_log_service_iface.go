package service

import (
	"go-log-service/internal/dto"
	"go-log-service/internal/model"
)

type AdminLogService interface {
	MatchFilters(
		pageDTO dto.PageDto,
		page int,
		perPage int,
	) (dto.PaginationResult[model.AdminAuditLog], error)

	PostAudit(audit dto.AuditDto) error
}
