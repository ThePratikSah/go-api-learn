package database

type InMemoryStore interface {
	Set(key, val string)
	Get(key string) (string, bool)
	Delete(key string)
}

type UserRepositoryInterface interface {
	CreateNewUser(key, val string)
	GetUser(key string) (string, error)
	DeleteUser(key string)
}
