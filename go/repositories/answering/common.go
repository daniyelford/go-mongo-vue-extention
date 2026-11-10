package answering

import (
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrVoiceListNotFound       = errors.New("voice list not found")
	ErrVoiceListItemNotFound   = errors.New("voice list item not found")
	ErrQuestionNotFound        = errors.New("question not found")
	ErrInvalidArgument         = errors.New("invalid argument")
	ErrInvalidID               = errors.New("invalid id")
	ErrAnswerVoiceListNotFound = errors.New("answer voice list not found")
	ErrAnswerNotFound          = errors.New("answer not found")
	ErrInvalidUserID           = errors.New("invalid user id")
	ErrNotFound                = mongo.ErrNoDocuments
	ErrDuplicateKey            = errors.New("duplicate key")
	ErrVoiceNotFound           = errors.New("voice not found")
)

func validateID(id primitive.ObjectID) error {
	if id.IsZero() {
		return ErrInvalidID
	}
	return nil
}

func validateUserID(userID primitive.ObjectID) error {
	if userID.IsZero() {
		return ErrInvalidUserID
	}
	return nil
}

func validateString(value string) error {
	if strings.TrimSpace(value) == "" {
		return ErrInvalidArgument
	}
	return nil
}

func wrapRepoError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}

	var writeException mongo.WriteException
	if errors.As(err, &writeException) {
		for _, writeError := range writeException.WriteErrors {
			if writeError.Code == 11000 {
				return true
			}
		}
	}

	var commandError mongo.CommandError
	if errors.As(err, &commandError) && commandError.Code == 11000 {
		return true
	}

	return false
}
