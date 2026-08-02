package app

import (
	"context"
	"errors"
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
	sqlite := database.NewSqlite()

	// 2. Init repositories & services
	userRepo := repository.NewUserRepository(sqlite)

	// 3. Init handlers
	userHandler := handler.NewHandler(userRepo)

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
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	log.Println("Closing database connections...")
	return a.sqlite.Close()
}
