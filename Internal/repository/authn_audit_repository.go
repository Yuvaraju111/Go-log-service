package repository

import (
	"context"

	"go-log-service/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AuthnAuditRepository interface {

	// Equivalent to: auditRepository.insert(auditLog)
	Insert(ctx context.Context, log model.ServiceAuditLog) error

	// Equivalent to: mongoTemplate.find(query) + count
	FindWithFilter(
		ctx context.Context,
		filter bson.M,
		opts *options.FindOptions,
	) ([]model.ServiceAuditLog, int64, error)

	// Equivalent to: findByIdentifier
	FindByIdentifier(
		ctx context.Context,
		identifier string,
	) ([]model.ServiceAuditLog, error)
}
