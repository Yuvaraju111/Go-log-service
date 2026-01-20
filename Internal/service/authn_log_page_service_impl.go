package service

import (
	"context"
	"time"

	"go-log-service/internal/dto"
	"go-log-service/internal/model"
	"go-log-service/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type authnLogPageServiceImpl struct {
	repo repository.AuthnAuditRepository
}

func NewAuthnLogPageService(
	repo repository.AuthnAuditRepository,
) AuthnLogPageService {
	return &authnLogPageServiceImpl{repo: repo}
}

func (s *authnLogPageServiceImpl) MatchFilters(
	pageDTO dto.PageDto,
	page int,
	perPage int,
) (*dto.PaginationResult[model.ServiceAuditLog], error) {

	filter := bson.M{}

	// =============================
	// DATE FILTERS (IST → UTC)
	// =============================
	if pageDTO.StartDate != nil || pageDTO.EndDate != nil {

		timeFilter := bson.M{}
		ist, _ := time.LoadLocation("Asia/Kolkata")

		if pageDTO.StartDate != nil && *pageDTO.StartDate != "" {
			start, err := time.ParseInLocation("2006-01-02", *pageDTO.StartDate, ist)
			if err == nil {
				timeFilter["$gte"] = start.UTC()
			}
		}

		if pageDTO.EndDate != nil && *pageDTO.EndDate != "" {
			end, err := time.ParseInLocation("2006-01-02", *pageDTO.EndDate, ist)
			if err == nil {
				end = end.Add(24*time.Hour - time.Nanosecond)
				timeFilter["$lte"] = end.UTC()
			}
		}

		if len(timeFilter) > 0 {
			filter["timestamp"] = timeFilter
		}
	}

	// =============================
	// PAGINATION + SORT
	// =============================
	opts := options.Find().
		SetSkip(int64(page * perPage)).
		SetLimit(int64(perPage)).
		SetSort(bson.M{"timestamp": -1})

	data, total, err := s.repo.FindWithFilter(
		context.Background(),
		filter,
		opts,
	)
	if err != nil {
		return nil, err
	}

	return &dto.PaginationResult[model.ServiceAuditLog]{
		Data:         data,
		CurrentPage: page + 1,
		TotalCount:  total,
		TotalPages:  int((total + int64(perPage) - 1) / int64(perPage)),
	}, nil
}
