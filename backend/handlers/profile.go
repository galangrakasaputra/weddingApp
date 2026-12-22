
package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/repositories"

	"github.com/jackc/pgx/v5"
)

type ProfileHandler struct {
	UserRepository *repositories.UserRepository
}

func NewProfileHandler(userRepository *repositories.UserRepository) *ProfileHandler {
	return &ProfileHandler{
		UserRepository: userRepository,
	}
}

func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userIDValue := r.Context().Value(middleware.UserIDContextKey)

	userIDString, ok := userIDValue.(string)
	if !ok {
		http.Error(w, `{"message":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	userID, err := strconv.ParseInt(userIDString, 10, 64)
	if err != nil || userID <= 0 {
		http.Error(w, `{"message":"User ID tidak valid"}`, http.StatusUnauthorized)
		return
	}

	user, err := h.UserRepository.FindByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, `{"message":"User tidak ditemukan"}`, http.StatusNotFound)
			return
		}

		http.Error(w, `{"message":"Gagal mengambil profil"}`, http.StatusInternalServerError)
		return
	}

	user.Password = ""

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Profil berhasil diambil",
		"user":    user,
	})
}
