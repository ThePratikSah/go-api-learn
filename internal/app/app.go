package app

import (
	"log"
	"net/http"

	"github.com/thepratiksah/go-api-learn/internal/database"
	"github.com/thepratiksah/go-api-learn/internal/handler"
	"github.com/thepratiksah/go-api-learn/internal/repository"
)

type App struct {
	server *http.Server
	sqlite *database.Sqlite3
}

func NewApp(addr string) *App {
	// 1. Init infrastructure (DB, cache)
	store := database.NewStore()
	sqlite := database.NewSqlite()

	// 2. Init repositories & services
	userRepo := repository.NewUserRepository(store, sqlite)

	// 3. Init handlers
	userHandler := handler.NewHandler(userRepo, store)

	// 4. Setup router & routes
	mux := http.NewServeMux()

	mux.HandleFunc("POST /signup", userHandler.CreateUser)
	mux.HandleFunc("POST /login", userHandler.LoginUser)

	return &App{
		server: &http.Server{
			Addr:    addr,
			Handler: mux,
		},
		sqlite: sqlite,
	}
}

func (a *App) Start() error {
	log.Printf("Server running on %s\n", a.server.Addr)
	return a.server.ListenAndServe()
}

func (a *App) Close() error {
	log.Println("Closing database connections...")
	return a.sqlite.Close()
}
