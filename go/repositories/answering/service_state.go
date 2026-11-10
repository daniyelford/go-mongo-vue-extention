package answering

import (
	"context"
	"errors"
	"time"

	models "go-mongo-vue-extention-go/models/answering"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ServiceStateRepository interface {
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*models.ServiceState, error)
	SetActive(ctx context.Context, userID primitive.ObjectID, active bool) (*models.ServiceState, error)
}

type serviceStateRepository struct {
	collection *mongo.Collection
}

func NewServiceStateRepository(db *mongo.Database) ServiceStateRepository {
	return &serviceStateRepository{
		collection: db.Collection("answering_service_states"),
	}
}

func (r *serviceStateRepository) GetByUserID(
	ctx context.Context,
	userID primitive.ObjectID,
) (*models.ServiceState, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	var state models.ServiceState

	err := r.collection.FindOne(ctx, bson.M{
		"user_id": userID,
	}).Decode(&state)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return &models.ServiceState{
			UserID: userID,
			Active: false,
		}, nil
	}

	if err != nil {
		return nil, wrapRepoError("get answering service state", err)
	}

	return &state, nil
}

func (r *serviceStateRepository) SetActive(
	ctx context.Context,
	userID primitive.ObjectID,
	active bool,
) (*models.ServiceState, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	now := time.Now()

	updateFields := bson.M{
		"active":     active,
		"updated_at": now,
	}

	if active {
		updateFields["started_at"] = now
	} else {
		updateFields["started_at"] = nil
	}

	update := bson.M{
		"$set": updateFields,
		"$setOnInsert": bson.M{
			"user_id":    userID,
			"created_at": now,
		},
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var state models.ServiceState

	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"user_id": userID},
		update,
		opts,
	).Decode(&state)

	if err != nil {
		return nil, wrapRepoError("update answering service state", err)
	}

	return &state, nil
}
