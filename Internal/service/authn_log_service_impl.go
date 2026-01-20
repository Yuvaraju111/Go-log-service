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

type authnLogServiceImpl struct {
	repo repository.AuthnAuditRepository
}

func NewAuthnLogService(
	repo repository.AuthnAuditRepository,
) AuthnLogService {
	return &authnLogServiceImpl{
		repo: repo,
	}
}

/* =========================
   Helper functions
   ========================= */

func strVal(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

func sigVal(s *model.SignatureType) model.SignatureType {
	if s != nil {
		return *s
	}
	return model.NONE
}

/* =========================
   PostAudit
   =========================
   Java:
   ServiceAuditLog PostAudit(AuditDTO auditDTO)
*/
func (s *authnLogServiceImpl) PostAudit(
	audit dto.AuthnAuditDto,
) (*model.ServiceAuditLog, error) {

	log := model.ServiceAuditLog{
		ServiceName:        model.ServiceName(audit.ServiceName),
		TransactionType:    audit.TransactionType,
		LogMessageType:     audit.LogMessageType,
		SignatureType:      sigVal(audit.SignatureType),

		Identifier:         audit.Identifier,
		CorrelationID:      audit.CorrelationID,
		TransactionID:      audit.TransactionID,
		SubTransactionID:   strVal(audit.SubTransactionID),

		Timestamp:          time.Now(),
		StartTime:          audit.StartTime,
		EndTime:            strVal(audit.EndTime),

		GeoLocation:        strVal(audit.GeoLocation),
		CallStack:          strVal(audit.CallStack),

		LogMessage:         audit.LogMessage,
		TransactionSubType: strVal(audit.TransactionSubType),

		ServiceProviderName:    strVal(audit.ServiceProviderName),
		ServiceProviderAppName: strVal(audit.ServiceProviderAppName),

		ESealUsed:          audit.ESealUsed,
		Checksum:           audit.Checksum,
	}

	if err := s.repo.Insert(context.Background(), log); err != nil {
		return nil, err
	}

	return &log, nil
}

/* =========================
   MatchFilters
   =========================
   Java:
   Page<ServiceAuditLog> matchFilters(NiraPageDTO pageDTO, Pageable pageable)
*/
func (s *authnLogServiceImpl) MatchFilters(
	pageDTO dto.NiraPageDto,
	page int,
	perPage int,
) ([]model.ServiceAuditLog, int64, error) {

	filter := bson.M{
		"serviceName":    model.SUBSCRIBER_ONBOARDED,
		"logMessageType": model.FAILURE,
	}

	// documentNumber → logMessage regex
	if pageDTO.DocumentNumber != nil {
		filter["logMessage"] = bson.M{
			"$regex": "^" + *pageDTO.DocumentNumber,
		}
	}

	// date filters
	if pageDTO.StartDate != nil || pageDTO.EndDate != nil {
		timeFilter := bson.M{}

		if pageDTO.StartDate != nil {
			start, _ := time.Parse("2006-01-02 15:04:05", *pageDTO.StartDate)
			timeFilter["$gte"] = start
		}

		if pageDTO.EndDate != nil {
			end, _ := time.Parse("2006-01-02 15:04:05", *pageDTO.EndDate)
			timeFilter["$lt"] = end
		}

		filter["timestamp"] = timeFilter
	}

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
		return nil, 0, err
	}

	return data, total, nil
}

/* =========================
   FindByIdentifier
   =========================
   Java:
   List<ServiceAuditLog> findByIdentifier(String id)
*/
func (s *authnLogServiceImpl) FindByIdentifier(
	identifier string,
) ([]model.ServiceAuditLog, error) {
	return s.repo.FindByIdentifier(
		context.Background(),
		identifier,
	)
}

/* =========================
   GetLastOtp
   =========================
   Java:
   POST /audit-logs/onboarding/otp
*/
func (s *authnLogServiceImpl) GetLastOtp(
	otp dto.OtpDto,
) (*model.ServiceAuditLog, bool, error) {

	logs, err := s.repo.FindByIdentifier(
		context.Background(),
		otp.Identifier,
	)
	if err != nil {
		return nil, false, err
	}

	for _, log := range logs {
		if log.ServiceName == model.REGISTRATION_OTP_SENT {
			return &log, true, nil
		}
	}

	return nil, false, nil
}

/* =========================
   GetOnboardingLogs
   =========================
   Java:
   POST /audit-logs/onboarding/log
*/
func (s *authnLogServiceImpl) GetOnboardingLogs(
	otp dto.OtpDto,
) (interface{}, error) {

	logs, err := s.repo.FindByIdentifier(
		context.Background(),
		otp.Identifier,
	)
	if err != nil {
		return nil, err
	}

	response := map[string]interface{}{
		"identifier": otp.Identifier,
		"logs":       logs,
	}

	return response, nil
}
