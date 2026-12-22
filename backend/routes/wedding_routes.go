package routes

import (
	"net/http"

	"backend/handlers"
	"backend/middleware"
)

func RegisterWeddingRoutes(
	mux *http.ServeMux,
	weddingHandler *handlers.WeddingHandler,
) {
	mux.Handle(
		"POST /api/weddings",
		middleware.AuthMiddleware(
			http.HandlerFunc(weddingHandler.Create),
		),
	)

	mux.Handle(
		"GET /api/weddings",
		middleware.AuthMiddleware(
			http.HandlerFunc(weddingHandler.GetAll),
		),
	)

	mux.Handle(
		"GET /api/weddings/{id}",
		middleware.AuthMiddleware(
			http.HandlerFunc(weddingHandler.GetByID),
		),
	)

	mux.Handle(
		"PUT /api/weddings/{id}",
		middleware.AuthMiddleware(
			http.HandlerFunc(weddingHandler.Update),
		),
	)

	mux.Handle(
		"DELETE /api/weddings/{id}",
		middleware.AuthMiddleware(
			http.HandlerFunc(weddingHandler.Delete),
		),
	)
}
