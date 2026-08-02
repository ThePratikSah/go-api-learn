package repository

import "github.com/thepratiksah/go-api-learn/internal/database"

var _ database.UserRepositoryInterface = (*UserRepository)(nil)

type UserRepository struct {
	store *database.Store
}

func NewUserRepository(store *database.Store) *UserRepository {
	return &UserRepository{
		store: store,
	}
}

func (r *UserRepository) CreateNewUser(key, val string) {
	r.store.Set(key, val)
}

func (r *UserRepository) GetUser(key string) string {
	val, ok := r.store.Get(key)
	if ok {
		return val
	}
	return ""
}

func (r *UserRepository) DeleteUser(key string) {
	r.store.Delete(key)
}
