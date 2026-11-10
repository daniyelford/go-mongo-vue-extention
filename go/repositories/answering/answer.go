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

type AnswerRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, answer *models.Answer) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.Answer, error)
	GetByQuestionID(ctx context.Context, userID, questionID primitive.ObjectID) ([]models.Answer, error)
	GetActiveByQuestionID(ctx context.Context, userID, questionID primitive.ObjectID) ([]models.Answer, error)
	GetByStatus(ctx context.Context, userID primitive.ObjectID, status models.AnswerStatus) ([]models.Answer, error)
	GetHighestPriorityByQuestionID(ctx context.Context, userID, questionID primitive.ObjectID) (*models.Answer, error)
	Update(ctx context.Context, userID primitive.ObjectID, answer *models.Answer) error
	UpdateStatus(ctx context.Context, userID, id primitive.ObjectID, status models.AnswerStatus) error
	UpdatePriority(ctx context.Context, userID, id primitive.ObjectID, priority int) error
	SetText(ctx context.Context, userID, id primitive.ObjectID, text *string) error
	SetRates(ctx context.Context, userID, id primitive.ObjectID, rates map[string]any) error
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	DeleteByQuestionID(ctx context.Context, userID, questionID primitive.ObjectID) error
	CountByQuestionID(ctx context.Context, userID, questionID primitive.ObjectID) (int64, error)
}

type answerRepository struct {
	collection         *mongo.Collection
	questionCollection *mongo.Collection
}

func NewAnswerRepository(db *mongo.Database) AnswerRepository {
	return &answerRepository{
		collection:         db.Collection("answers"),
		questionCollection: db.Collection("questions"),
	}
}

func (r *answerRepository) ensureQuestion(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) error {
	if err := validateID(questionID); err != nil {
		return err
	}

	err := r.questionCollection.FindOne(ctx, bson.M{
		"_id":     questionID,
		"user_id": userID,
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrQuestionNotFound
	}
	if err != nil {
		return wrapRepoError("validate answer question ownership", err)
	}

	return nil
}

func (r *answerRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	answer *models.Answer,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if answer == nil {
		return ErrInvalidArgument
	}
	if err := r.ensureQuestion(ctx, userID, answer.QuestionID); err != nil {
		return err
	}

	now := time.Now()

	if answer.ID.IsZero() {
		answer.ID = primitive.NewObjectID()
	}
	if answer.CreatedAt.IsZero() {
		answer.CreatedAt = now
	}

	answer.UserID = userID
	answer.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, answer)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create answer", ErrDuplicateKey)
		}
		return wrapRepoError("create answer", err)
	}

	return nil
}

func (r *answerRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.Answer, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var answer models.Answer

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&answer)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get answer by id", ErrAnswerNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get answer by id", err)
	}

	return &answer, nil
}

func (r *answerRepository) GetByQuestionID(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) ([]models.Answer, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureQuestion(ctx, userID, questionID); err != nil {
		return nil, err
	}

	return r.findAnswers(ctx, bson.M{
		"user_id":     userID,
		"question_id": questionID,
	}, "get answers by question")
}

func (r *answerRepository) GetActiveByQuestionID(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) ([]models.Answer, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureQuestion(ctx, userID, questionID); err != nil {
		return nil, err
	}

	return r.findAnswers(ctx, bson.M{
		"user_id":     userID,
		"question_id": questionID,
		"status":      models.AnswerStatusActive,
	}, "get active answers by question")
}

func (r *answerRepository) GetByStatus(
	ctx context.Context,
	userID primitive.ObjectID,
	status models.AnswerStatus,
) ([]models.Answer, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findAnswers(ctx, bson.M{
		"user_id": userID,
		"status":  status,
	}, "get answers by status")
}

func (r *answerRepository) GetHighestPriorityByQuestionID(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) (*models.Answer, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := r.ensureQuestion(ctx, userID, questionID); err != nil {
		return nil, err
	}

	var answer models.Answer

	opts := options.FindOne().SetSort(bson.D{
		{Key: "priority", Value: 1},
		{Key: "created_at", Value: 1},
		{Key: "_id", Value: 1},
	})

	err := r.collection.FindOne(ctx, bson.M{
		"user_id":     userID,
		"question_id": questionID,
		"status":      models.AnswerStatusActive,
	}, opts).Decode(&answer)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get highest priority answer", ErrAnswerNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get highest priority answer", err)
	}

	return &answer, nil
}

func (r *answerRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	answer *models.Answer,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if answer == nil {
		return ErrInvalidArgument
	}
	if err := validateID(answer.ID); err != nil {
		return err
	}
	if err := r.ensureQuestion(ctx, userID, answer.QuestionID); err != nil {
		return err
	}

	now := time.Now()

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     answer.ID,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"question_id": answer.QuestionID,
			"text":        answer.Text,
			"rates":       answer.Rates,
			"priority":    answer.Priority,
			"status":      answer.Status,
			"updated_at":  now,
		},
	})

	if err != nil {
		return wrapRepoError("update answer", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update answer", ErrAnswerNotFound)
	}

	answer.UserID = userID
	answer.UpdatedAt = now

	return nil
}

func (r *answerRepository) UpdateStatus(
	ctx context.Context,
	userID, id primitive.ObjectID,
	status models.AnswerStatus,
) error {
	return r.updateField(ctx, userID, id, bson.M{
		"status": status,
	}, "update answer status")
}

func (r *answerRepository) UpdatePriority(
	ctx context.Context,
	userID, id primitive.ObjectID,
	priority int,
) error {
	return r.updateField(ctx, userID, id, bson.M{
		"priority": priority,
	}, "update answer priority")
}

func (r *answerRepository) SetText(
	ctx context.Context,
	userID, id primitive.ObjectID,
	text *string,
) error {
	return r.updateField(ctx, userID, id, bson.M{
		"text": text,
	}, "set answer text")
}

func (r *answerRepository) SetRates(
	ctx context.Context,
	userID, id primitive.ObjectID,
	rates map[string]any,
) error {
	return r.updateField(ctx, userID, id, bson.M{
		"rates": rates,
	}, "set answer rates")
}

func (r *answerRepository) updateField(
	ctx context.Context,
	userID, id primitive.ObjectID,
	fields bson.M,
	operation string,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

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
		return wrapRepoError(operation, ErrAnswerNotFound)
	}

	return nil
}

func (r *answerRepository) Delete(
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
		return wrapRepoError("delete answer", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete answer", ErrAnswerNotFound)
	}

	return nil
}

func (r *answerRepository) DeleteByQuestionID(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := r.ensureQuestion(ctx, userID, questionID); err != nil {
		return err
	}

	_, err := r.collection.DeleteMany(ctx, bson.M{
		"user_id":     userID,
		"question_id": questionID,
	})
	if err != nil {
		return wrapRepoError("delete answers by question", err)
	}

	return nil
}

func (r *answerRepository) CountByQuestionID(
	ctx context.Context,
	userID, questionID primitive.ObjectID,
) (int64, error) {
	if err := validateUserID(userID); err != nil {
		return 0, err
	}
	if err := r.ensureQuestion(ctx, userID, questionID); err != nil {
		return 0, err
	}

	count, err := r.collection.CountDocuments(ctx, bson.M{
		"user_id":     userID,
		"question_id": questionID,
	})
	if err != nil {
		return 0, wrapRepoError("count answers by question", err)
	}

	return count, nil
}

func (r *answerRepository) findAnswers(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.Answer, error) {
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

	answers := make([]models.Answer, 0)
	if err := cursor.All(ctx, &answers); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return answers, nil
}
