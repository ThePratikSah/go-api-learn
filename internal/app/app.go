package app

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/thepratiksah/quik-auth/internal/database"
	"github.com/thepratiksah/quik-auth/internal/handler"
	"github.com/thepratiksah/quik-auth/internal/repository"
	"github.com/thepratiksah/quik-auth/internal/routes"
)

type App struct {
	server *http.Server
	sql    *database.Sql
}

func NewApp(addr string) *App {
	// 1. Init infrastructure (DB, cache)
	sql := database.NewSql()

	// 2. Init repositories & services
	userRepo := repository.NewUserRepository(sql)

	// 3. Init handlers
	userHandler := handler.NewHandler(userRepo)

	// 4. Setup router & routes
	router := routes.RegisterRoutes(routes.Handler{
		User: userHandler,
	})

	return &App{
		server: &http.Server{
			Addr:    addr,
			Handler: router,
		},
		sql: sql,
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
	return a.sql.Close()
}
