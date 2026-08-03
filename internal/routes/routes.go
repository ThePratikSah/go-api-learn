package routes

import (
	"net/http"

	"github.com/thepratiksah/quik-auth/internal/handler"
)

type Handler struct {
	User *handler.Handler
}

func RegisterRoutes(h Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", h.User.LoginUser)
	mux.HandleFunc("POST /register", h.User.CreateUser)

	return mux
}
