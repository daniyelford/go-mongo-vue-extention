package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"go-mongo-vue-extention-go/config"
	"go-mongo-vue-extention-go/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type answeringUserContextKey string

const AnsweringUserIDContextKey answeringUserContextKey = "answering_user_id"

func AnsweringUserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mobile, ok := r.Context().Value(MobileContextKey).(string)
		if !ok || mobile == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if config.MongoClient == nil {
			http.Error(w, "database unavailable", http.StatusInternalServerError)
			return
		}

		dbName := os.Getenv("DB_NAME")
		if dbName == "" {
			http.Error(w, "database configuration error", http.StatusInternalServerError)
			return
		}

		userCollection := config.MongoClient.
			Database(dbName).
			Collection("users")

		var user models.User

		err := userCollection.FindOne(
			r.Context(),
			bson.M{"mobile": mobile},
		).Decode(&user)

		if err != nil {
			http.Error(w, "user not found", http.StatusUnauthorized)
			return
		}

		if user.ID.IsZero() {
			http.Error(w, "invalid user", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(
			r.Context(),
			AnsweringUserIDContextKey,
			user.ID,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AnsweringUserIDFromContext(ctx context.Context) (primitive.ObjectID, bool) {
	userID, ok := ctx.Value(AnsweringUserIDContextKey).(primitive.ObjectID)
	return userID, ok && !userID.IsZero()
}

// Keep JSON responses available for future Answering handlers.
func writeAnsweringError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
