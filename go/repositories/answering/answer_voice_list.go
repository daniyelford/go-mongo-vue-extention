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

type AnswerVoiceListRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, relation *models.AnswerVoiceList) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.AnswerVoiceList, error)
	GetByAnswerID(ctx context.Context, userID, answerID primitive.ObjectID) ([]models.AnswerVoiceList, error)
	GetByVoiceListID(ctx context.Context, userID, voiceListID primitive.ObjectID) ([]models.AnswerVoiceList, error)
	GetByAnswerAndVoiceList(ctx context.Context, userID, answerID, voiceListID primitive.ObjectID) (*models.AnswerVoiceList, error)
	Update(ctx context.Context, userID primitive.ObjectID, relation *models.AnswerVoiceList) error
	UpdatePriority(ctx context.Context, userID, id primitive.ObjectID, priority int) error
	Exists(ctx context.Context, userID, answerID, voiceListID primitive.ObjectID) (bool, error)
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	DeleteByAnswerID(ctx context.Context, userID, answerID primitive.ObjectID) error
	DeleteByVoiceListID(ctx context.Context, userID, voiceListID primitive.ObjectID) error
	CountByAnswerID(ctx context.Context, userID, answerID primitive.ObjectID) (int64, error)
}

type answerVoiceListRepository struct {
	collection          *mongo.Collection
	answerCollection    *mongo.Collection
	voiceListCollection *mongo.Collection
}

func NewAnswerVoiceListRepository(db *mongo.Database) AnswerVoiceListRepository {
	return &answerVoiceListRepository{
		collection:          db.Collection("answer_voice_lists"),
		answerCollection:    db.Collection("answers"),
		voiceListCollection: db.Collection("voice_list"),
	}
}

func (r *answerVoiceListRepository) ensureAnswer(
	ctx context.Context,
	userID, answerID primitive.ObjectID,
) error {
	if err := validateID(answerID); err != nil {
		return err
	}

	err := r.answerCollection.FindOne(ctx, bson.M{
		"_id":     answerID,
		"user_id": userID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrAnswerNotFound
	}
	if err != nil {
		return wrapRepoError("validate answer ownership", err)
	}

	return nil
}

func (r *answerVoiceListRepository) ensureVoiceList(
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

func (r *answerVoiceListRepository) validateRelations(
	ctx context.Context,
	userID, answerID, voiceListID primitive.ObjectID,
) error {
	if err := r.ensureAnswer(ctx, userID, answerID); err != nil {
		return err
	}
	return r.ensureVoiceList(ctx, userID, voiceListID)
}

func (r *answerVoiceListRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	relation *models.AnswerVoiceList,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if relation == nil {
		return ErrInvalidArgument
	}
	if err := r.validateRelations(ctx, userID, relation.AnswerID, relation.VoiceListID); err != nil {
		return err
	}

	now := time.Now()

	if relation.ID.IsZero() {
		relation.ID = primitive.NewObjectID()
	}
	if relation.CreatedAt.IsZero() {
		relation.CreatedAt = now
	}

	relation.UserID = userID
	relation.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, relation)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create answer voice list relation", ErrDuplicateKey)
		}
		return wrapRepoError("create answer voice list relation", err)
	}

	return nil
}

func (r *answerVoiceListRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.AnswerVoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var relation models.AnswerVoiceList

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&relation)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get answer voice list relation", ErrAnswerVoiceListNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get answer voice list relation", err)
	}

	return &relation, nil
}

func (r *answerVoiceListRepository) GetByAnswerID(
	ctx context.Context,
	userID, answerID primitive.ObjectID,
) ([]models.AnswerVoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureAnswer(ctx, userID, answerID); err != nil {
		return nil, err
	}

	return r.findRelations(ctx, bson.M{
		"user_id":   userID,
		"answer_id": answerID,
	}, "get relations by answer")
}

func (r *answerVoiceListRepository) GetByVoiceListID(
	ctx context.Context,
	userID, voiceListID primitive.ObjectID,
) ([]models.AnswerVoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureVoiceList(ctx, userID, voiceListID); err != nil {
		return nil, err
	}

	return r.findRelations(ctx, bson.M{
		"user_id":       userID,
		"voice_list_id": voiceListID,
	}, "get relations by voice list")
}

func (r *answerVoiceListRepository) GetByAnswerAndVoiceList(
	ctx context.Context,
	userID, answerID, voiceListID primitive.ObjectID,
) (*models.AnswerVoiceList, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.validateRelations(ctx, userID, answerID, voiceListID); err != nil {
		return nil, err
	}

	var relation models.AnswerVoiceList

	err := r.collection.FindOne(ctx, bson.M{
		"user_id":       userID,
		"answer_id":     answerID,
		"voice_list_id": voiceListID,
	}).Decode(&relation)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get relation by answer and voice list", ErrAnswerVoiceListNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get relation by answer and voice list", err)
	}

	return &relation, nil
}

func (r *answerVoiceListRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	relation *models.AnswerVoiceList,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if relation == nil {
		return ErrInvalidArgument
	}
	if err := validateID(relation.ID); err != nil {
		return err
	}
	if err := r.validateRelations(ctx, userID, relation.AnswerID, relation.VoiceListID); err != nil {
		return err
	}

	now := time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     relation.ID,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"answer_id":     relation.AnswerID,
			"voice_list_id": relation.VoiceListID,
			"priority":      relation.Priority,
			"updated_at":    now,
		},
	})

	if err != nil {
		return wrapRepoError("update answer voice list relation", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update answer voice list relation", ErrAnswerVoiceListNotFound)
	}

	relation.UserID = userID
	relation.UpdatedAt = now

	return nil
}

func (r *answerVoiceListRepository) UpdatePriority(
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

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"priority":   priority,
			"updated_at": time.Now(),
		},
	})

	if err != nil {
		return wrapRepoError("update relation priority", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update relation priority", ErrAnswerVoiceListNotFound)
	}

	return nil
}

func (r *answerVoiceListRepository) Exists(
	ctx context.Context,
	userID, answerID, voiceListID primitive.ObjectID,
) (bool, error) {
	if err := validateUserID(userID); err != nil {
		return false, err
	}
	if err := r.validateRelations(ctx, userID, answerID, voiceListID); err != nil {
		return false, err
	}

	err := r.collection.FindOne(ctx, bson.M{
		"user_id":       userID,
		"answer_id":     answerID,
		"voice_list_id": voiceListID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, wrapRepoError("check answer voice list relation", err)
	}

	return true, nil
}

func (r *answerVoiceListRepository) Delete(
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
		return wrapRepoError("delete answer voice list relation", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete answer voice list relation", ErrAnswerVoiceListNotFound)
	}

	return nil
}

func (r *answerVoiceListRepository) DeleteByAnswerID(
	ctx context.Context,
	userID, answerID primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := r.ensureAnswer(ctx, userID, answerID); err != nil {
		return err
	}

	_, err := r.collection.DeleteMany(ctx, bson.M{
		"user_id":   userID,
		"answer_id": answerID,
	})
	if err != nil {
		return wrapRepoError("delete relations by answer", err)
	}

	return nil
}

func (r *answerVoiceListRepository) DeleteByVoiceListID(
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
		return wrapRepoError("delete relations by voice list", err)
	}

	return nil
}

func (r *answerVoiceListRepository) CountByAnswerID(
	ctx context.Context,
	userID, answerID primitive.ObjectID,
) (int64, error) {
	if err := validateUserID(userID); err != nil {
		return 0, err
	}
	if err := r.ensureAnswer(ctx, userID, answerID); err != nil {
		return 0, err
	}

	count, err := r.collection.CountDocuments(ctx, bson.M{
		"user_id":   userID,
		"answer_id": answerID,
	})
	if err != nil {
		return 0, wrapRepoError("count relations by answer", err)
	}

	return count, nil
}

func (r *answerVoiceListRepository) findRelations(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.AnswerVoiceList, error) {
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

	relations := make([]models.AnswerVoiceList, 0)
	if err := cursor.All(ctx, &relations); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return relations, nil
}
