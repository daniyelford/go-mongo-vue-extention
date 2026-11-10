package answering

import "go.mongodb.org/mongo-driver/bson/primitive"

type VoiceList struct {
	BaseModel
	UseLevelAlwaysAsDefault bool `bson:"use_level_always_as_default" json:"use_level_always_as_default"`
	Priority                int  `bson:"priority" json:"priority"`
}

type VoiceListItem struct {
	BaseModel
	VoiceListID primitive.ObjectID `bson:"voice_list_id" json:"voice_list_id"`
	VoiceID     primitive.ObjectID `bson:"voice_id" json:"voice_id"`
	Priority    int                `bson:"priority" json:"priority"`
}
