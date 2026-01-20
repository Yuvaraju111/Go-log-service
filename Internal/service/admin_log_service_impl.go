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

type adminLogServiceImpl struct {
	repo repository.AdminAuditRepository
}

func NewAdminLogService(repo repository.AdminAuditRepository) AdminLogService {
	return &adminLogServiceImpl{
		repo: repo,
	}
}

func (s *adminLogServiceImpl) MatchFilters(
	pageDTO dto.PageDto,
	page int,
	perPage int,
) (dto.PaginationResult[model.AdminAuditLog], error) {

	filter := bson.M{}

	// =============================
	// DATE FILTERS (IST BUSINESS SAFE)
	// =============================
	if pageDTO.StartDate != nil || pageDTO.EndDate != nil {

		timeFilter := bson.M{}
		ist, _ := time.LoadLocation("Asia/Kolkata")

		// Start date → start of day IST → UTC
		if pageDTO.StartDate != nil && *pageDTO.StartDate != "" {
			startLocal, err := time.ParseInLocation(
				"2006-01-02",
				*pageDTO.StartDate,
				ist,
			)
			if err == nil {
				timeFilter["$gte"] = startLocal.UTC()
			}
		}

		// End date → end of day IST → UTC
		if pageDTO.EndDate != nil && *pageDTO.EndDate != "" {
			endLocal, err := time.ParseInLocation(
				"2006-01-02",
				*pageDTO.EndDate, // ✅ FIXED
				ist,
			)
			if err == nil {
				endLocal = endLocal.Add(24*time.Hour - time.Nanosecond)
				timeFilter["$lte"] = endLocal.UTC()
			}
		}

		if len(timeFilter) > 0 {
			filter["timestamp"] = timeFilter
		}
	}

	// =============================
	// STRING FILTERS
	// =============================
	if pageDTO.UserName != nil && *pageDTO.UserName != "" {
		filter["userName"] = *pageDTO.UserName
	}

	if pageDTO.ModuleName != nil && *pageDTO.ModuleName != "" {
		filter["moduleName"] = *pageDTO.ModuleName
	}

	// =============================
	// PAGINATION
	// =============================
	skip := int64(page * perPage)
	limit := int64(perPage)

	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.M{"timestamp": -1})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	data, total, err := s.repo.Find(ctx, filter, opts)
	if err != nil {
		return dto.PaginationResult[model.AdminAuditLog]{}, err
	}

	return dto.PaginationResult[model.AdminAuditLog]{
		Data:         data,
		CurrentPage: page + 1,
		TotalCount:  total,
		TotalPages:  int((total + int64(perPage) - 1) / int64(perPage)),
	}, nil
}

func (s *adminLogServiceImpl) PostAudit(audit dto.AuditDto) error {

	log := model.AdminAuditLog{
		ModuleName:         audit.ModuleName,
		ServiceName:        audit.ServiceName,
		ActivityName:       audit.ActivityName,
		UserName:           audit.UserName,
		Timestamp:          time.Now().UTC(), // best practice
		DataTransformation: audit.DataTransformation,
		LogMessageType:     audit.LogMessageType,
		LogMessage:         audit.LogMessage,
		Checksum:           audit.Checksum,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.repo.Insert(ctx, log)
}
