package routes

import (
	"net/http"

	"backend/handlers"
	"backend/middleware"
)

func RegisterAuthRoutes(
	mux *http.ServeMux,
	authHandler *handlers.AuthHandler,
	profileHandler *handlers.ProfileHandler,
) {
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.Handle(
		"GET /api/profile",
		middleware.AuthMiddleware(
			http.HandlerFunc(profileHandler.GetProfile),
		),
	)
}
