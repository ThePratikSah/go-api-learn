package repository

import (
	"context"

	"github.com/thepratiksah/quik-auth/internal/database"
	"github.com/thepratiksah/quik-auth/internal/model"
	"gorm.io/gorm"
)

var _ database.UserRepositoryInterface = (*UserRepository)(nil)

type UserRepository struct {
	sql *database.Sql
}

func NewUserRepository(
	sql *database.Sql,
) *UserRepository {
	if sql == nil {
		panic("sql can't be nil in UserRepository")
	}
	return &UserRepository{
		sql: sql,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user model.User) error {
	return gorm.G[model.User](r.sql.DB).Create(ctx, &user)
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uint) (model.User, error) {
	user, err := gorm.G[model.User](r.sql.DB).Where("id = ?", id).First(ctx)
	return user, err
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	user, err := gorm.G[model.User](r.sql.DB).Where("email = ?", email).First(ctx)
	return user, err
}

func (r *UserRepository) UpdateUserPassword(ctx context.Context, id uint, password string) (bool, error) {
	if _, err := gorm.G[model.User](r.sql.DB).Where("id = ?", id).Update(ctx, "password", password); err != nil {
		return false, err
	}
	return true, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uint) (bool, error) {
	if _, err := gorm.G[model.User](r.sql.DB).Where("id = ?", id).Delete(ctx); err != nil {
		return false, err
	}
	return true, nil
}
