package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"go-mongo-vue-extention-go/config"
	"go-mongo-vue-extention-go/middleware"
	answeringRepo "go-mongo-vue-extention-go/repositories/answering"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func answeringUserID(r *http.Request) (primitive.ObjectID, error) {
	mobile, ok := r.Context().Value(middleware.MobileContextKey).(string)
	if !ok || mobile == "" {
		return primitive.NilObjectID, mongo.ErrNoDocuments
	}

	if config.MongoClient == nil {
		return primitive.NilObjectID, mongo.ErrClientDisconnected
	}

	db := config.MongoClient.Database(os.Getenv("DB_NAME"))

	var user struct {
		ID primitive.ObjectID `bson:"_id"`
	}

	err := db.Collection("users").FindOne(
		r.Context(),
		bson.M{"mobile": mobile},
	).Decode(&user)

	if err != nil {
		return primitive.NilObjectID, err
	}

	return user.ID, nil
}

func answeringServiceResponse(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func answeringServiceUser(
	w http.ResponseWriter,
	r *http.Request,
) (primitive.ObjectID, bool) {
	userID, err := answeringUserID(r)
	if err != nil {
		answeringServiceResponse(w, http.StatusUnauthorized, map[string]any{
			"success": false,
			"error":   "user not found or unauthorized",
		})
		return primitive.NilObjectID, false
	}

	return userID, true
}

func AnsweringServiceStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := answeringServiceUser(w, r)
	if !ok {
		return
	}

	db := config.MongoClient.Database(os.Getenv("DB_NAME"))
	repo := answeringRepo.NewServiceStateRepository(db)

	state, err := repo.GetByUserID(r.Context(), userID)
	if err != nil {
		answeringServiceResponse(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "failed to get service status",
		})
		return
	}

	answeringServiceResponse(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    state,
	})
}

func StartAnsweringService(w http.ResponseWriter, r *http.Request) {
	setAnsweringServiceActive(w, r, true)
}

func StopAnsweringService(w http.ResponseWriter, r *http.Request) {
	setAnsweringServiceActive(w, r, false)
}

func setAnsweringServiceActive(
	w http.ResponseWriter,
	r *http.Request,
	active bool,
) {
	userID, ok := answeringServiceUser(w, r)
	if !ok {
		return
	}

	db := config.MongoClient.Database(os.Getenv("DB_NAME"))
	repo := answeringRepo.NewServiceStateRepository(db)

	state, err := repo.SetActive(r.Context(), userID, active)
	if err != nil {
		answeringServiceResponse(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "failed to update service status",
		})
		return
	}

	message := "service stopped"
	if active {
		message = "service started"
	}

	answeringServiceResponse(w, http.StatusOK, map[string]any{
		"success":   true,
		"message":   message,
		"data":      state,
		"timestamp": time.Now(),
	})
}
