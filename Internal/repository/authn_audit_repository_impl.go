package repository

import (
	"context"

	"go-log-service/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type authnAuditRepositoryImpl struct {
	collection *mongo.Collection
}

func NewAuthnAuditRepository(
	db *mongo.Database,
) AuthnAuditRepository {
	return &authnAuditRepositoryImpl{
		collection: db.Collection("auditlogs"),
	}
}


func (r *authnAuditRepositoryImpl) Insert(
	ctx context.Context,
	log model.ServiceAuditLog,
) error {
	_, err := r.collection.InsertOne(ctx, log)
	return err
}

func (r *authnAuditRepositoryImpl) FindWithFilter(
	ctx context.Context,
	filter bson.M,
	opts *options.FindOptions,
) ([]model.ServiceAuditLog, int64, error) {

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var results []model.ServiceAuditLog
	if err := cursor.All(ctx, &results); err != nil {
		return nil, 0, err
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

func (r *authnAuditRepositoryImpl) FindByIdentifier(
	ctx context.Context,
	identifier string,
) ([]model.ServiceAuditLog, error) {

	filter := bson.M{"identifier": identifier}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.ServiceAuditLog
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
