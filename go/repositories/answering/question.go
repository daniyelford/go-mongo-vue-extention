package answering

import (
	"context"
	"errors"
	"strings"
	"time"

	models "go-mongo-vue-extention-go/models/answering"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type QuestionRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, question *models.Question) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.Question, error)
	GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.Question, error)
	GetActive(ctx context.Context, userID primitive.ObjectID) ([]models.Question, error)
	GetByVoiceID(ctx context.Context, userID, voiceID primitive.ObjectID) ([]models.Question, error)
	SearchByKeyword(ctx context.Context, userID primitive.ObjectID, keyword string) ([]models.Question, error)
	SearchByText(ctx context.Context, userID primitive.ObjectID, text string) ([]models.Question, error)
	GetByIDs(ctx context.Context, userID primitive.ObjectID, ids []primitive.ObjectID) ([]models.Question, error)
	Update(ctx context.Context, userID primitive.ObjectID, question *models.Question) error
	UpdateStatus(ctx context.Context, userID, id primitive.ObjectID, status models.QuestionStatus) error
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	Count(ctx context.Context, userID primitive.ObjectID) (int64, error)
	CountActive(ctx context.Context, userID primitive.ObjectID) (int64, error)
}

type questionRepository struct {
	collection      *mongo.Collection
	voiceCollection *mongo.Collection
}

func NewQuestionRepository(db *mongo.Database) QuestionRepository {
	return &questionRepository{
		collection:      db.Collection("questions"),
		voiceCollection: db.Collection("voices"),
	}
}

func (r *questionRepository) ensureVoice(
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
		return wrapRepoError("validate question voice ownership", err)
	}

	return nil
}

func (r *questionRepository) validateVoice(
	ctx context.Context,
	userID primitive.ObjectID,
	voiceID *primitive.ObjectID,
) error {
	if voiceID == nil {
		return nil
	}

	return r.ensureVoice(ctx, userID, *voiceID)
}

func (r *questionRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	question *models.Question,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if question == nil {
		return ErrInvalidArgument
	}

	question.Question = strings.TrimSpace(question.Question)
	if err := validateString(question.Question); err != nil {
		return err
	}

	if err := r.validateVoice(ctx, userID, question.VoiceID); err != nil {
		return err
	}

	now := time.Now()

	if question.ID.IsZero() {
		question.ID = primitive.NewObjectID()
	}
	if question.CreatedAt.IsZero() {
		question.CreatedAt = now
	}

	question.UserID = userID
	question.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, question)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create question", ErrDuplicateKey)
		}
		return wrapRepoError("create question", err)
	}

	return nil
}

func (r *questionRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var question models.Question

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&question)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get question by id", ErrQuestionNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get question by id", err)
	}

	return &question, nil
}

func (r *questionRepository) GetAll(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findQuestions(ctx, bson.M{
		"user_id": userID,
	}, "get all questions")
}

func (r *questionRepository) GetActive(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findQuestions(ctx, bson.M{
		"user_id": userID,
		"status":  models.QuestionStatusActive,
	}, "get active questions")
}

func (r *questionRepository) GetByVoiceID(
	ctx context.Context,
	userID, voiceID primitive.ObjectID,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureVoice(ctx, userID, voiceID); err != nil {
		return nil, err
	}

	return r.findQuestions(ctx, bson.M{
		"user_id":  userID,
		"voice_id": voiceID,
	}, "get questions by voice")
}

func (r *questionRepository) SearchByKeyword(
	ctx context.Context,
	userID primitive.ObjectID,
	keyword string,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	keyword = strings.TrimSpace(keyword)
	if err := validateString(keyword); err != nil {
		return nil, err
	}

	return r.findQuestions(ctx, bson.M{
		"user_id":  userID,
		"keywords": keyword,
	}, "search questions by keyword")
}

func (r *questionRepository) SearchByText(
	ctx context.Context,
	userID primitive.ObjectID,
	searchText string,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	searchText = strings.TrimSpace(searchText)
	if err := validateString(searchText); err != nil {
		return nil, err
	}

	return r.findQuestions(ctx, bson.M{
		"user_id": userID,
		"$text": bson.M{
			"$search": searchText,
		},
	}, "search questions by text")
}

func (r *questionRepository) GetByIDs(
	ctx context.Context,
	userID primitive.ObjectID,
	ids []primitive.ObjectID,
) ([]models.Question, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []models.Question{}, nil
	}

	for _, id := range ids {
		if err := validateID(id); err != nil {
			return nil, err
		}
	}

	return r.findQuestions(ctx, bson.M{
		"user_id": userID,
		"_id": bson.M{
			"$in": ids,
		},
	}, "get questions by ids")
}

func (r *questionRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	question *models.Question,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if question == nil {
		return ErrInvalidArgument
	}
	if err := validateID(question.ID); err != nil {
		return err
	}

	question.Question = strings.TrimSpace(question.Question)
	if err := validateString(question.Question); err != nil {
		return err
	}

	if err := r.validateVoice(ctx, userID, question.VoiceID); err != nil {
		return err
	}

	now := time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     question.ID,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"voice_id":   question.VoiceID,
			"question":   question.Question,
			"keywords":   question.Keywords,
			"variables":  question.Variables,
			"status":     question.Status,
			"updated_at": now,
		},
	})

	if err != nil {
		return wrapRepoError("update question", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update question", ErrQuestionNotFound)
	}

	question.UserID = userID
	question.UpdatedAt = now

	return nil
}

func (r *questionRepository) UpdateStatus(
	ctx context.Context,
	userID, id primitive.ObjectID,
	status models.QuestionStatus,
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
			"status":     status,
			"updated_at": time.Now(),
		},
	})

	if err != nil {
		return wrapRepoError("update question status", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update question status", ErrQuestionNotFound)
	}

	return nil
}

func (r *questionRepository) Delete(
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
		return wrapRepoError("delete question", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete question", ErrQuestionNotFound)
	}

	return nil
}

func (r *questionRepository) Count(
	ctx context.Context,
	userID primitive.ObjectID,
) (int64, error) {
	return r.countQuestions(ctx, userID, bson.M{
		"user_id": userID,
	}, "count questions")
}

func (r *questionRepository) CountActive(
	ctx context.Context,
	userID primitive.ObjectID,
) (int64, error) {
	return r.countQuestions(ctx, userID, bson.M{
		"user_id": userID,
		"status":  models.QuestionStatusActive,
	}, "count active questions")
}

func (r *questionRepository) countQuestions(
	ctx context.Context,
	userID primitive.ObjectID,
	filter bson.M,
	operation string,
) (int64, error) {
	if err := validateUserID(userID); err != nil {
		return 0, err
	}

	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, wrapRepoError(operation, err)
	}

	return count, nil
}

func (r *questionRepository) findQuestions(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.Question, error) {
	opts := options.Find().SetSort(bson.D{
		{Key: "created_at", Value: -1},
		{Key: "_id", Value: -1},
	})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, wrapRepoError(operation, err)
	}
	defer cursor.Close(ctx)

	questions := make([]models.Question, 0)
	if err := cursor.All(ctx, &questions); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return questions, nil
}
