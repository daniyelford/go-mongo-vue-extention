package answering

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EnsureIndexes creates the indexes required by the answering repositories.
// It uses the existing MongoDB database connection.
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	if db == nil {
		return fmt.Errorf("answering indexes: nil database")
	}

	indexes := []struct {
		collection string
		models     []mongo.IndexModel
	}{
		{
			collection: "voices",
			models: []mongo.IndexModel{
				index(
					"idx_voices_user_created",
					bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}},
					false,
				),
				index(
					"idx_voices_user_type_created",
					bson.D{{Key: "user_id", Value: 1}, {Key: "type", Value: 1}, {Key: "created_at", Value: -1}},
					false,
				),
				index(
					"idx_voices_user_keywords",
					bson.D{{Key: "user_id", Value: 1}, {Key: "keywords", Value: 1}},
					false,
				),
				index(
					"idx_voices_text",
					bson.D{
						{Key: "text", Value: "text"},
						{Key: "keywords", Value: "text"},
					},
					false,
				),
			},
		},
		{
			collection: "voice_list",
			models: []mongo.IndexModel{
				index(
					"idx_voice_list_user_priority",
					bson.D{{Key: "user_id", Value: 1}, {Key: "priority", Value: 1}, {Key: "created_at", Value: -1}},
					false,
				),
			},
		},
		{
			collection: "voice_list_items",
			models: []mongo.IndexModel{
				index(
					"uq_voice_list_items_user_list_voice",
					bson.D{{Key: "user_id", Value: 1}, {Key: "voice_list_id", Value: 1}, {Key: "voice_id", Value: 1}},
					true,
				),
				index(
					"idx_voice_list_items_user_list_priority",
					bson.D{{Key: "user_id", Value: 1}, {Key: "voice_list_id", Value: 1}, {Key: "priority", Value: 1}},
					false,
				),
				index(
					"idx_voice_list_items_user_voice",
					bson.D{{Key: "user_id", Value: 1}, {Key: "voice_id", Value: 1}},
					false,
				),
			},
		},
		{
			collection: "questions",
			models: []mongo.IndexModel{
				index(
					"idx_questions_user_created",
					bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}},
					false,
				),
				index(
					"idx_questions_user_status",
					bson.D{{Key: "user_id", Value: 1}, {Key: "status", Value: 1}, {Key: "created_at", Value: -1}},
					false,
				),
				index(
					"idx_questions_user_voice",
					bson.D{{Key: "user_id", Value: 1}, {Key: "voice_id", Value: 1}},
					false,
				),
				index(
					"idx_questions_user_keywords",
					bson.D{{Key: "user_id", Value: 1}, {Key: "keywords", Value: 1}},
					false,
				),
				index(
					"idx_questions_text",
					bson.D{
						{Key: "question", Value: "text"},
						{Key: "keywords", Value: "text"},
					},
					false,
				),
			},
		},
		{
			collection: "answers",
			models: []mongo.IndexModel{
				index(
					"idx_answers_user_question_priority",
					bson.D{{Key: "user_id", Value: 1}, {Key: "question_id", Value: 1}, {Key: "priority", Value: 1}, {Key: "created_at", Value: 1}, {Key: "_id", Value: 1}},
					false,
				),
				index(
					"idx_answers_user_status",
					bson.D{{Key: "user_id", Value: 1}, {Key: "status", Value: 1}},
					false,
				),
			},
		},
		{
			collection: "answer_voice_lists",
			models: []mongo.IndexModel{
				index(
					"uq_answer_voice_lists_user_answer_list",
					bson.D{{Key: "user_id", Value: 1}, {Key: "answer_id", Value: 1}, {Key: "voice_list_id", Value: 1}},
					true,
				),
				index(
					"idx_answer_voice_lists_user_list_priority",
					bson.D{{Key: "user_id", Value: 1}, {Key: "voice_list_id", Value: 1}, {Key: "priority", Value: 1}},
					false,
				),
			},
		},
		{
			collection: "answering_service_states",
			models: []mongo.IndexModel{
				index(
					"uq_answering_service_states_user",
					bson.D{{Key: "user_id", Value: 1}},
					true,
				),
			},
		},
	}
	for _, group := range indexes {
		collection := db.Collection(group.collection)
		if _, err := collection.Indexes().CreateMany(ctx, group.models); err != nil {
			return fmt.Errorf(
				"create indexes on %s: %w",
				group.collection,
				err,
			)
		}
	}
	return nil
}

func index(name string, keys bson.D, unique bool) mongo.IndexModel {
	return mongo.IndexModel{
		Keys: keys,
		Options: options.Index().
			SetName(name).
			SetUnique(unique),
	}
}
