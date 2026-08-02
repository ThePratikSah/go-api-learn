package repository

import (
	"context"

	"github.com/thepratiksah/go-api-learn/internal/database"
	"github.com/thepratiksah/go-api-learn/internal/model"
	"gorm.io/gorm"
)

var _ database.UserRepositoryInterface = (*UserRepository)(nil)

type UserRepository struct {
	sqlite *database.Sqlite3
}

func NewUserRepository(
	sqlite *database.Sqlite3,
) *UserRepository {
	if sqlite == nil {
		panic("sqlite or store can't be nil in UserRepository")
	}
	return &UserRepository{
		sqlite: sqlite,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user model.User) error {
	return gorm.G[model.User](r.sqlite.DB).Create(ctx, &user)
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uint) (model.User, error) {
	user, err := gorm.G[model.User](r.sqlite.DB).Where("id = ?", id).First(ctx)
	return user, err
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	user, err := gorm.G[model.User](r.sqlite.DB).Where("email = ?", email).First(ctx)
	return user, err
}

func (r *UserRepository) UpdateUserPassword(ctx context.Context, id uint, password string) (bool, error) {
	if _, err := gorm.G[model.User](r.sqlite.DB).Where("id = ?", id).Update(ctx, "password", password); err != nil {
		return false, err
	}
	return true, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uint) (bool, error) {
	if _, err := gorm.G[model.User](r.sqlite.DB).Where("id = ?", id).Delete(ctx); err != nil {
		return false, err
	}
	return true, nil
}
