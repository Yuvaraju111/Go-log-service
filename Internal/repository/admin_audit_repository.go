package repository

import (
	"context"

	"go-log-service/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AdminAuditRepository interface {
	Insert(ctx context.Context, log model.AdminAuditLog) error

	Find(
		ctx context.Context,
		filter bson.M,
		opts *options.FindOptions,
	) ([]model.AdminAuditLog, int64, error)
}
