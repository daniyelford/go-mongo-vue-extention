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

type VoiceListItemRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, item *models.VoiceListItem) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.VoiceListItem, error)
	GetByVoiceListID(ctx context.Context, userID, voiceListID primitive.ObjectID) ([]models.VoiceListItem, error)
	GetByVoiceID(ctx context.Context, userID, voiceID primitive.ObjectID) ([]models.VoiceListItem, error)
	GetByVoiceListAndVoice(ctx context.Context, userID, voiceListID, voiceID primitive.ObjectID) (*models.VoiceListItem, error)
	Update(ctx context.Context, userID primitive.ObjectID, item *models.VoiceListItem) error
	UpdatePriority(ctx context.Context, userID, id primitive.ObjectID, priority int) error
	Exists(ctx context.Context, userID, voiceListID, voiceID primitive.ObjectID) (bool, error)
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	DeleteByVoiceListID(ctx context.Context, userID, voiceListID primitive.ObjectID) error
	DeleteByVoiceID(ctx context.Context, userID, voiceID primitive.ObjectID) error
	CountByVoiceListID(ctx context.Context, userID, voiceListID primitive.ObjectID) (int64, error)
	SetPriorityByVoiceListAndVoice(ctx context.Context, userID, voiceListID, voiceID primitive.ObjectID, priority int) error
}

type voiceListItemRepository struct {
	collection          *mongo.Collection
	voiceListCollection *mongo.Collection
	voiceCollection     *mongo.Collection
}

func NewVoiceListItemRepository(db *mongo.Database) VoiceListItemRepository {
	return &voiceListItemRepository{
		collection:          db.Collection("voice_list_items"),
		voiceListCollection: db.Collection("voice_list"),
		voiceCollection:     db.Collection("voices"),
	}
}

func (r *voiceListItemRepository) ensureVoiceList(
	ctx context.Context,
	userID, voiceListID primitive.ObjectID,
) error {
	if err := validateID(voiceListID); err != nil {
		return err
	}

	err := r.voiceListCollection.FindOne(ctx, bson.M{
		"_id":     voiceListID,
		"user_id": userID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrVoiceListNotFound
	}
	if err != nil {
		return wrapRepoError("validate voice list ownership", err)
	}

	return nil
}

func (r *voiceListItemRepository) ensureVoice(
	ctx context.Context,
	userID, voiceID primitive.ObjectID,
) error {
	if err := validateID(voiceID); err != nil {
		return err
	}

	err := r.voiceCollection.FindOne(ctx, bson.M{
		"_id":     voiceID,
		"user_id": userID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrVoiceNotFound
	}
	if err != nil {
		return wrapRepoError("validate voice ownership", err)
	}

	return nil
}

func (r *voiceListItemRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	item *models.VoiceListItem,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if item == nil {
		return ErrInvalidArgument
	}

	if err := r.ensureVoiceList(ctx, userID, item.VoiceListID); err != nil {
		return err
	}
	if err := r.ensureVoice(ctx, userID, item.VoiceID); err != nil {
		return err
	}

	now := time.Now()

	if item.ID.IsZero() {
		item.ID = primitive.NewObjectID()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}

	item.UserID = userID
	item.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create voice list item", ErrDuplicateKey)
		}
		return wrapRepoError("create voice list item", err)
	}

	return nil
}

func (r *voiceListItemRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.VoiceListItem, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var item models.VoiceListItem

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&item)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get voice list item", ErrVoiceListItemNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get voice list item", err)
	}

	return &item, nil
}

func (r *voiceListItemRepository) GetByVoiceListID(
	ctx context.Context,
	userID, voiceListID primitive.ObjectID,
) ([]models.VoiceListItem, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return nil, err
	}

	return r.findItems(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
	}, "get items by voice list")
}

func (r *voiceListItemRepository) GetByVoiceID(
	ctx context.Context,
	userID, voiceID primitive.ObjectID,
) ([]models.VoiceListItem, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return nil, err
	}

	return r.findItems(ctx, bson.M{
		"user_id":  userID,
		"voice_id": voiceID,
	}, "get items by voice")
}

func (r *voiceListItemRepository) GetByVoiceListAndVoice(
	ctx context.Context,
	userID, voiceListID, voiceID primitive.ObjectID,
) (*models.VoiceListItem, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return nil, err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return nil, err
	}

	var item models.VoiceListItem

	err := r.collection.FindOne(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
		"voice_id":      voiceID,
	}).Decode(&item)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get voice list item by relation", ErrVoiceListItemNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get voice list item by relation", err)
	}

	return &item, nil
}

func (r *voiceListItemRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	item *models.VoiceListItem,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if item == nil {
		return ErrInvalidArgument
	}
	if err := validateID(item.ID); err != nil {
		return err
	}
	if err := r.ensureVoiceList(ctx, userID, item.VoiceListID); err != nil {
		return err
	}
	if err := r.ensureVoice(ctx, userID, item.VoiceID); err != nil {
		return err
	}

	now := time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     item.ID,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"voice_list_id": item.VoiceListID,
			"voice_id":      item.VoiceID,
			"priority":      item.Priority,
			"updated_at":    now,
		},
	})

	if err != nil {
		return wrapRepoError("update voice list item", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update voice list item", ErrVoiceListItemNotFound)
	}

	item.UserID = userID
	item.UpdatedAt = now

	return nil
}

func (r *voiceListItemRepository) UpdatePriority(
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

	return r.updateItemPriority(ctx, userID, bson.M{
		"_id": id,
	}, priority, "update voice list item priority")
}

func (r *voiceListItemRepository) Exists(
	ctx context.Context,
	userID, voiceListID, voiceID primitive.ObjectID,
) (bool, error) {
	if err := validateUserID(userID); err != nil {
		return false, err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return false, err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return false, err
	}

	err := r.collection.FindOne(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
		"voice_id":      voiceID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, wrapRepoError("check voice list item existence", err)
	}

	return true, nil
}

func (r *voiceListItemRepository) Delete(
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
		return wrapRepoError("delete voice list item", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete voice list item", ErrVoiceListItemNotFound)
	}

	return nil
}

func (r *voiceListItemRepository) DeleteByVoiceListID(
	ctx context.Context,
	userID, voiceListID primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return err
	}

	_, err := r.collection.DeleteMany(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
	})
	if err != nil {
		return wrapRepoError("delete items by voice list", err)
	}

	return nil
}

func (r *voiceListItemRepository) DeleteByVoiceID(
	ctx context.Context,
	userID, voiceID primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return err
	}

	_, err := r.collection.DeleteMany(ctx, bson.M{
		"user_id":  userID,
		"voice_id": voiceID,
	})
	if err != nil {
		return wrapRepoError("delete items by voice", err)
	}

	return nil
}

func (r *voiceListItemRepository) CountByVoiceListID(
	ctx context.Context,
	userID, voiceListID primitive.ObjectID,
) (int64, error) {
	if err := validateUserID(userID); err != nil {
		return 0, err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return 0, err
	}

	count, err := r.collection.CountDocuments(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
	})
	if err != nil {
		return 0, wrapRepoError("count voice list items", err)
	}

	return count, nil
}

func (r *voiceListItemRepository) SetPriorityByVoiceListAndVoice(
	ctx context.Context,
	userID, voiceListID, voiceID primitive.ObjectID,
	priority int,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return err
	}

	return r.updateItemPriority(ctx, userID, bson.M{
		"voice_list_id": voiceListID,
		"voice_id":      voiceID,
	}, priority, "set voice list item priority")
}

func (r *voiceListItemRepository) updateItemPriority(
	ctx context.Context,
	userID primitive.ObjectID,
	filter bson.M,
	priority int,
	operation string,
) error {
	filter["user_id"] = userID

	result, err := r.collection.UpdateOne(ctx, filter, bson.M{
		"$set": bson.M{
			"priority":   priority,
			"updated_at": time.Now(),
		},
	})

	if err != nil {
		return wrapRepoError(operation, err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError(operation, ErrVoiceListItemNotFound)
	}

	return nil
}

func (r *voiceListItemRepository) findItems(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.VoiceListItem, error) {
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

	items := make([]models.VoiceListItem, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return items, nil
}
