package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/thepratiksah/go-api-learn/internal/database"
	"github.com/thepratiksah/go-api-learn/internal/helper"
	"github.com/thepratiksah/go-api-learn/internal/model"
	"github.com/thepratiksah/go-api-learn/internal/repository"
)

type Handler struct {
	r     *repository.UserRepository
	store *database.Store
}

func NewHandler(repository *repository.UserRepository, store *database.Store) *Handler {
	return &Handler{
		r:     repository,
		store: store,
	}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid method")
		return
	}
	var user model.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	// before storing this, check if the user exists
	id, exists := h.store.Get(user.Email)
	if exists {
		helper.RespondWithError(w, http.StatusConflict, "user with this email already exists")
		return
	}

	// here the user is extracted from body
	// we'll generate a new uuid and use it as key for storing the user
	id = uuid.NewString()
	user.ID = id
	hash, err := helper.HashPassword(user.Password)
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "something went wrong")
	}
	user.Password = hash
	usr, err := helper.UserToString(user)
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	// writing to database
	h.store.Set(user.Email, id) // for getting the user id at login time
	h.r.CreateNewUser(id, usr)

	helper.RespondWithJSON(w, http.StatusCreated, user)
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid method")
		return
	}

	var user model.LoginUser

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	// check if the user exists or not
	userId, ok := h.store.Get(user.Email)
	if !ok {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	// get user from database and then compare the password
	userStr := h.r.GetUser(userId)
	if userStr == "" {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	// unmarshal the user string
	userPtr, err := helper.StringToUser(userStr)
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	if !helper.ComparePassword(userPtr.Password, user.Password) {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	newUser := *userPtr
	helper.RespondWithJSON(w, http.StatusOK, newUser)
}
