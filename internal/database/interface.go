package database

import (
	"context"

	"github.com/thepratiksah/go-api-learn/internal/model"
)

type UserRepositoryInterface interface {
	CreateUser(ctx context.Context, user model.User) error
	GetUserByID(ctx context.Context, id uint) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateUserPassword(ctx context.Context, id uint, password string) (bool, error)
	DeleteUser(ctx context.Context, id uint) (bool, error)
}
