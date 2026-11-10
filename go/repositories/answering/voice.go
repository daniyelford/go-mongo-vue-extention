package answering

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	models "go-mongo-vue-extention-go/models/answering"
)

type VoiceRepository interface {
	Create(ctx context.Context, userID primitive.ObjectID, voice *models.Voice) error
	GetByID(ctx context.Context, userID, id primitive.ObjectID) (*models.Voice, error)
	GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.Voice, error)
	GetByType(ctx context.Context, userID primitive.ObjectID, voiceType string) ([]models.Voice, error)
	SearchByKeyword(ctx context.Context, userID primitive.ObjectID, keyword string) ([]models.Voice, error)
	SearchByText(ctx context.Context, userID primitive.ObjectID, text string) ([]models.Voice, error)
	GetByIDs(ctx context.Context, userID primitive.ObjectID, ids []primitive.ObjectID) ([]models.Voice, error)
	Update(ctx context.Context, userID primitive.ObjectID, voice *models.Voice) error
	AddKeyword(ctx context.Context, userID, id primitive.ObjectID, keyword string) error
	RemoveKeyword(ctx context.Context, userID, id primitive.ObjectID, keyword string) error
	SetFileDetails(ctx context.Context, userID, id primitive.ObjectID, fileDetails *models.VoiceFileDetails) error
	ClearFileDetails(ctx context.Context, userID, id primitive.ObjectID) error
	Delete(ctx context.Context, userID, id primitive.ObjectID) error
	Count(ctx context.Context, userID primitive.ObjectID) (int64, error)
}

type voiceRepository struct {
	collection *mongo.Collection
}

func NewVoiceRepository(db *mongo.Database) VoiceRepository {
	return &voiceRepository{
		collection: db.Collection("voices"),
	}
}

func (r *voiceRepository) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	voice *models.Voice,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if voice == nil {
		return ErrInvalidArgument
	}

	voice.Text = strings.TrimSpace(voice.Text)
	voice.Type = strings.TrimSpace(voice.Type)

	if err := validateString(voice.Text); err != nil {
		return err
	}
	if err := validateString(voice.Type); err != nil {
		return err
	}

	now := time.Now()

	if voice.ID.IsZero() {
		voice.ID = primitive.NewObjectID()
	}
	if voice.CreatedAt.IsZero() {
		voice.CreatedAt = now
	}

	voice.UserID = userID
	voice.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, voice)
	if err != nil {
		if isDuplicateKeyError(err) {
			return wrapRepoError("create voice", ErrDuplicateKey)
		}
		return wrapRepoError("create voice", err)
	}

	return nil
}

func (r *voiceRepository) GetByID(
	ctx context.Context,
	userID, id primitive.ObjectID,
) (*models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if err := validateID(id); err != nil {
		return nil, err
	}

	var voice models.Voice

	err := r.collection.FindOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&voice)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, wrapRepoError("get voice by id", ErrVoiceNotFound)
	}
	if err != nil {
		return nil, wrapRepoError("get voice by id", err)
	}

	return &voice, nil
}

func (r *voiceRepository) GetAll(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	return r.findVoices(ctx, bson.M{"user_id": userID}, "get all voices")
}

func (r *voiceRepository) GetByType(
	ctx context.Context,
	userID primitive.ObjectID,
	voiceType string,
) ([]models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	voiceType = strings.TrimSpace(voiceType)
	if err := validateString(voiceType); err != nil {
		return nil, err
	}

	filter := bson.M{
		"user_id": userID,
		"type":    voiceType,
	}

	return r.findVoices(ctx, filter, "get voices by type")
}

func (r *voiceRepository) SearchByKeyword(
	ctx context.Context,
	userID primitive.ObjectID,
	keyword string,
) ([]models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	keyword = strings.TrimSpace(keyword)
	if err := validateString(keyword); err != nil {
		return nil, err
	}

	filter := bson.M{
		"user_id":  userID,
		"keywords": keyword,
	}

	return r.findVoices(ctx, filter, "search voices by keyword")
}

func (r *voiceRepository) SearchByText(
	ctx context.Context,
	userID primitive.ObjectID,
	searchText string,
) ([]models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	searchText = strings.TrimSpace(searchText)
	if err := validateString(searchText); err != nil {
		return nil, err
	}

	filter := bson.M{
		"user_id": userID,
		"$text": bson.M{
			"$search": searchText,
		},
	}

	return r.findVoices(ctx, filter, "search voices by text")
}

func (r *voiceRepository) GetByIDs(
	ctx context.Context,
	userID primitive.ObjectID,
	ids []primitive.ObjectID,
) ([]models.Voice, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []models.Voice{}, nil
	}

	for _, id := range ids {
		if err := validateID(id); err != nil {
			return nil, err
		}
	}

	filter := bson.M{
		"user_id": userID,
		"_id": bson.M{
			"$in": ids,
		},
	}

	return r.findVoices(ctx, filter, "get voices by ids")
}

func (r *voiceRepository) Update(
	ctx context.Context,
	userID primitive.ObjectID,
	voice *models.Voice,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if voice == nil {
		return ErrInvalidArgument
	}
	if err := validateID(voice.ID); err != nil {
		return err
	}

	voice.Text = strings.TrimSpace(voice.Text)
	voice.Type = strings.TrimSpace(voice.Type)

	if err := validateString(voice.Text); err != nil {
		return err
	}
	if err := validateString(voice.Type); err != nil {
		return err
	}

	now := time.Now()

	update := bson.M{
		"$set": bson.M{
			"file_details": voice.FileDetails,
			"text":         voice.Text,
			"type":         voice.Type,
			"keywords":     voice.Keywords,
			"variables":    voice.Variables,
			"updated_at":   now,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     voice.ID,
		"user_id": userID,
	}, update)

	if err != nil {
		return wrapRepoError("update voice", err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError("update voice", ErrVoiceNotFound)
	}

	voice.UserID = userID
	voice.UpdatedAt = now

	return nil
}

func (r *voiceRepository) AddKeyword(
	ctx context.Context,
	userID, id primitive.ObjectID,
	keyword string,
) error {
	return r.updateKeyword(ctx, userID, id, keyword, "$addToSet", "add voice keyword")
}

func (r *voiceRepository) RemoveKeyword(
	ctx context.Context,
	userID, id primitive.ObjectID,
	keyword string,
) error {
	return r.updateKeyword(ctx, userID, id, keyword, "$pull", "remove voice keyword")
}

func (r *voiceRepository) updateKeyword(
	ctx context.Context,
	userID, id primitive.ObjectID,
	keyword, operator, operation string,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

	keyword = strings.TrimSpace(keyword)
	if err := validateString(keyword); err != nil {
		return err
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}, bson.M{
		operator: bson.M{
			"keywords": keyword,
		},
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	})

	if err != nil {
		return wrapRepoError(operation, err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError(operation, ErrVoiceNotFound)
	}

	return nil
}

func (r *voiceRepository) SetFileDetails(
	ctx context.Context,
	userID, id primitive.ObjectID,
	fileDetails *models.VoiceFileDetails,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}
	if fileDetails == nil {
		return ErrInvalidArgument
	}

	return r.updateFileDetails(ctx, userID, id, fileDetails, "set voice file details")
}

func (r *voiceRepository) ClearFileDetails(
	ctx context.Context,
	userID, id primitive.ObjectID,
) error {
	if err := validateUserID(userID); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}

	return r.updateFileDetails(ctx, userID, id, nil, "clear voice file details")
}

func (r *voiceRepository) updateFileDetails(
	ctx context.Context,
	userID, id primitive.ObjectID,
	fileDetails *models.VoiceFileDetails,
	operation string,
) error {
	result, err := r.collection.UpdateOne(ctx, bson.M{
		"_id":     id,
		"user_id": userID,
	}, bson.M{
		"$set": bson.M{
			"file_details": fileDetails,
			"updated_at":   time.Now(),
		},
	})

	if err != nil {
		return wrapRepoError(operation, err)
	}
	if result.MatchedCount == 0 {
		return wrapRepoError(operation, ErrVoiceNotFound)
	}

	return nil
}

func (r *voiceRepository) Delete(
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
		return wrapRepoError("delete voice", err)
	}
	if result.DeletedCount == 0 {
		return wrapRepoError("delete voice", ErrVoiceNotFound)
	}

	return nil
}

func (r *voiceRepository) Count(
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
		return 0, wrapRepoError("count voices", err)
	}

	return count, nil
}

func (r *voiceRepository) findVoices(
	ctx context.Context,
	filter bson.M,
	operation string,
) ([]models.Voice, error) {
	opts := options.Find().SetSort(bson.D{
		{Key: "created_at", Value: -1},
		{Key: "_id", Value: -1},
	})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, wrapRepoError(operation, err)
	}
	defer cursor.Close(ctx)

	voices := make([]models.Voice, 0)
	if err := cursor.All(ctx, &voices); err != nil {
		return nil, wrapRepoError(operation, err)
	}

	return voices, nil
}
