package service

import (
	"go-log-service/internal/dto"
	"go-log-service/internal/model"
)

type AuthnLogService interface {

	// Kafka → Mongo
	PostAudit(
		audit dto.AuthnAuditDto,
	) (*model.ServiceAuditLog, error)

	// Pagination
	MatchFilters(
		pageDTO dto.NiraPageDto,
		page int,
		perPage int,
	) ([]model.ServiceAuditLog, int64, error)

	// Simple query
	FindByIdentifier(
		identifier string,
	) ([]model.ServiceAuditLog, error)

	// 🔽🔽 ADD THESE 🔽🔽

	// Java: getLastOtp(OtpDTO otpDTO)
	GetLastOtp(
		otp dto.OtpDto,
	) (*model.ServiceAuditLog, bool, error)

	// Java: onboardingLog(OtpDTO otpDTO)
	GetOnboardingLogs(
		otp dto.OtpDto,
	) (interface{}, error)
}
