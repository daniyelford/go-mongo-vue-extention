package answering

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ServiceState struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"-"`
	Active    bool               `bson:"active" json:"active"`
	StartedAt *time.Time         `bson:"started_at,omitempty" json:"started_at,omitempty"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}
