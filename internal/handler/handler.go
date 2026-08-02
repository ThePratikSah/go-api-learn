package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/thepratiksah/go-api-learn/internal/helper"
	"github.com/thepratiksah/go-api-learn/internal/model"
	"github.com/thepratiksah/go-api-learn/internal/repository"
	"gorm.io/gorm"
)

type Handler struct {
	r *repository.UserRepository
}

func NewHandler(repository *repository.UserRepository) *Handler {
	return &Handler{
		r: repository,
	}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user model.User // payload from req body

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if user.Email == "" || len(user.Password) < 8 {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email or password too short")
		return
	}

	existingUser, err := h.r.GetUserByEmail(r.Context(), user.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		helper.RespondWithError(w, http.StatusInternalServerError, "database error")
		return
	}

	if existingUser.Email != "" {
		helper.RespondWithError(w, http.StatusConflict, "user with this email already exists")
		return
	}

	hash, err := helper.HashPassword(user.Password)
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "something went wrong")
	}
	user.Password = hash
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	err = h.r.CreateUser(r.Context(), user)
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "failed to create user")
		return
	}
	helper.RespondWithJSON(w, http.StatusCreated, "user created")
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var user model.LoginUser

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	if user.Email == "" || len(user.Password) < 8 {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	existingUser, err := h.r.GetUserByEmail(r.Context(), user.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		helper.RespondWithError(w, http.StatusInternalServerError, "database error")
		return
	}

	if !helper.ComparePassword(existingUser.Password, user.Password) {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid email/password")
		return
	}

	responseUser := model.UserResponse{
		ID:        existingUser.ID,
		Name:      existingUser.Name,
		Email:     existingUser.Email,
		CreatedAt: existingUser.CreatedAt,
	}

	helper.RespondWithJSON(w, http.StatusOK, responseUser)
}
