package routes

import (
	"encoding/json"
	"net/http"

	"backend/handlers"
	"backend/repositories"
	"backend/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(db *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	// =====================================
	// USER REPOSITORY
	// =====================================

	userRepository := repositories.NewUserRepository(db)

	// =====================================
	// AUTH SERVICE & HANDLER
	// =====================================

	authService := services.NewAuthService(userRepository)
	authHandler := handlers.NewAuthHandler(authService)

	profileHandler := handlers.NewProfileHandler(userRepository)

	// =====================================
	// WEDDING REPOSITORY
	// =====================================

	weddingRepository := repositories.NewWeddingRepository(db)

	// =====================================
	// WEDDING SERVICE & HANDLER
	// =====================================

	weddingService := services.NewWeddingService(weddingRepository)
	weddingHandler := handlers.NewWeddingHandler(weddingService)

	// =====================================
	// AUTH ROUTES
	// =====================================

	RegisterAuthRoutes(mux, authHandler, profileHandler)

	// =====================================
	// WEDDING ROUTES
	// =====================================

	RegisterWeddingRoutes(mux, weddingHandler)

	// =====================================
	// HEALTH CHECK
	// =====================================

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Wedly API is running",
			"status":  "ok",
		})
	})

	return mux
}
