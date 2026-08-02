package helper

import (
	"encoding/json"
	"net/http"

	"github.com/thepratiksah/go-api-learn/internal/model"
)

func UserToString(user model.User) (string, error) {
	userData, err := json.Marshal(user)
	if err != nil {
		return "", err
	}
	return string(userData), nil
}

func StringToUser(userString string) (*model.User, error) {
	var user model.User
	if err := json.Unmarshal([]byte(userString), &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func RespondWithError(w http.ResponseWriter, code int, message string) {
	RespondWithJSON(w, code, map[string]string{"error": message})
}
