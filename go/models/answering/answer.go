package answering

import "go.mongodb.org/mongo-driver/bson/primitive"

type Answer struct {
	BaseModel
	QuestionID primitive.ObjectID `bson:"question_id" json:"question_id"`
	Text       *string            `bson:"text,omitempty" json:"text,omitempty"`
	Rates      map[string]any     `bson:"rates,omitempty" json:"rates,omitempty"`
	Priority   int                `bson:"priority" json:"priority"`
	Status     AnswerStatus       `bson:"status" json:"status"`
}

type AnswerVoiceList struct {
	BaseModel
	AnswerID    primitive.ObjectID `bson:"answer_id" json:"answer_id"`
	VoiceListID primitive.ObjectID `bson:"voice_list_id" json:"voice_list_id"`
	Priority    int                `bson:"priority" json:"priority"`
}
