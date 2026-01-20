package repository

import (
	"context"

	"go-log-service/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AdminAuditMongoRepository struct {
	collection *mongo.Collection
}

/*
Constructor
*/
func NewAdminAuditRepository(db *mongo.Database) AdminAuditRepository {
	return &AdminAuditMongoRepository{
		collection: db.Collection("auditlogs"),
	}
}

/*
Insert admin audit log (used by Kafka consumer)
*/
func (r *AdminAuditMongoRepository) Insert(
	ctx context.Context,
	log model.AdminAuditLog,
) error {
	_, err := r.collection.InsertOne(ctx, log)
	return err
}

/*
Find admin audit logs with filters + pagination
*/
func (r *AdminAuditMongoRepository) Find(
	ctx context.Context,
	filter bson.M,
	opts *options.FindOptions,
) ([]model.AdminAuditLog, int64, error) {

	// SAFETY: if filter is nil, use empty filter
	if filter == nil {
		filter = bson.M{}
	}

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var logs []model.AdminAuditLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}

	totalCount, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return logs, totalCount, nil
}
