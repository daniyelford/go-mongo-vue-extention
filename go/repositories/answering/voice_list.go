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

type VoiceListRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, voiceList *models.VoiceList) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.VoiceList, error)
	GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.VoiceList, error)
	GetDefaults(ctx context.Context, userID primitive.ObjectID) ([]models.VoiceList, error)
	GetByPriority(ctx context.Context, userID primitive.ObjectID, priority int) ([]models.VoiceList, error)
	Update(ctx context.Context, userID primitive.ObjectID, voiceList *models.VoiceList) error
	UpdatePriority(ctx context.Context, userID, id primitive.ObjectID, priority int) error
	SetAlwaysAsDefault(ctx context.Context, userID, id primitive.ObjectID, value bool) error
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	Count(ctx context.Context, userID primitive.ObjectID) (int64, error)
}

type voiceListRepository struct {
	collection *mongo.Collection
}

func NewVoiceListRepository(db *mongo.Database) VoiceListRepository {
	return &voiceListRepository{
		collection: db.Collection("voice_list"),
	}
}

func (r *voiceListRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	voiceList *models.VoiceList,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if voiceList == nil {
		return ErrInvalidArgument
	}

	now := time.Now()

	if voiceList.ID.IsZero() {
		voiceList.ID = primitive.NewObjectID()
	}
	if voiceList.CreatedAt.IsZero() {
		voiceList.CreatedAt = now
	}

	voiceList.UserID = userID
	voiceList.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, voiceList)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create voice list", ErrDuplicateKey)
		}
		return wrapRepoError("create voice list", err)
	}

	return nil
}

func (r *voiceListRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.VoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var voiceList models.VoiceList

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&voiceList)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get voice list by id", ErrVoiceListNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get voice list by id", err)
	}

	return &voiceList, nil
}

func (r *voiceListRepository) GetAll(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.VoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findVoiceLists(ctx, bson.M{
		"user_id": userID,
	}, "get all voice lists")
}

func (r *voiceListRepository) GetDefaults(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.VoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findVoiceLists(ctx, bson.M{
		"user_id":                     userID,
		"use_level_always_as_default": true,
	}, "get default voice lists")
}

func (r *voiceListRepository) GetByPriority(
	ctx context.Context,
	userID primitive.ObjectID,
	priority int,
) ([]models.VoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findVoiceLists(ctx, bson.M{
		"user_id":  userID,
		"priority": priority,
	}, "get voice lists by priority")
}

func (r *voiceListRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	voiceList *models.VoiceList,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if voiceList == nil {
		return ErrInvalidArgument
	}
	if err := validateID(voiceList.ID); err != nil {
		return err
	}

	now := time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     voiceList.ID,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"use_level_always_as_default": voiceList.UseLevelAlwaysAsDefault,
			"priority":                    voiceList.Priority,
			"updated_at":                  now,
		},
	})

	if err != nil {
		return wrapRepoError("update voice list", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update voice list", ErrVoiceListNotFound)
	}

	voiceList.UserID = userID
	voiceList.UpdatedAt = now

	return nil
}

func (r *voiceListRepository) UpdatePriority(
	ctx context.Context,
	userID, id primitive.ObjectID,
	priority int,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

	return r.updateField(ctx, userID, id, bson.M{
		"priority": priority,
	}, "update voice list priority")
}

func (r *voiceListRepository) SetAlwaysAsDefault(
	ctx context.Context,
	userID, id primitive.ObjectID,
	value bool,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

	return r.updateField(ctx, userID, id, bson.M{
		"use_level_always_as_default": value,
	}, "set voice list default")
}

func (r *voiceListRepository) updateField(
	ctx context.Context,
	userID, id primitive.ObjectID,
	fields bson.M,
	operation string,
) error {
	fields["updated_at"] = time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}, bson.M{
		"$set": fields,
	})

	if err != nil {
		return wrapRepoError(operation, err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError(operation, ErrVoiceListNotFound)
	}

	return nil
}

func (r *voiceListRepository) Delete(
	ctx context.Context,
	userID, id primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	})

	if err != nil {
		return wrapRepoError("delete voice list", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete voice list", ErrVoiceListNotFound)
	}

	return nil
}

func (r *voiceListRepository) Count(
	ctx context.Context,
	userID primitive.ObjectID,
) (int64, error) {
	if err := validateUserID(userID); err != nil {
		return 0, err
	}

	count, err := r.collection.CountDocuments(ctx, bson.M{
		"user_id": userID,
	})
	if err != nil {
		return 0, wrapRepoError("count voice lists", err)
	}

	return count, nil
}

func (r *voiceListRepository) findVoiceLists(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.VoiceList, error) {
	opts := options.Find().SetSort(bson.D{
		{Key: "priority", Value: 1},
		{Key: "created_at", Value: -1},
		{Key: "_id", Value: -1},
	})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, wrapRepoError(operation, err)
	}
	defer cursor.Close(ctx)

	voiceLists := make([]models.VoiceList, 0)
	if err := cursor.All(ctx, &voiceLists); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return voiceLists, nil
}
