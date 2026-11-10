package answering

import "go.mongodb.org/mongo-driver/bson/primitive"

type Question struct {
	BaseModel
	VoiceID   *primitive.ObjectID `bson:"voice_id,omitempty" json:"voice_id,omitempty"`
	Question  string              `bson:"question" json:"question"`
	Keywords  []string            `bson:"keywords,omitempty" json:"keywords,omitempty"`
	Variables map[string]any      `bson:"variables,omitempty" json:"variables,omitempty"`
	Status    QuestionStatus      `bson:"status" json:"status"`
}
