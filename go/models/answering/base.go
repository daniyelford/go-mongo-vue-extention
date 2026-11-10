package answering

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BaseModel struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"-"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type QuestionStatus string

const (
	QuestionStatusActive   QuestionStatus = "active"
	QuestionStatusInactive QuestionStatus = "inactive"
)

type AnswerStatus string

const (
	AnswerStatusActive   AnswerStatus = "active"
	AnswerStatusInactive AnswerStatus = "inactive"
)
