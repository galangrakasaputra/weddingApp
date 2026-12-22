package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"backend/models"
	"backend/services"
	"backend/utils"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
	}
}

// Register menangani proses pendaftaran user.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request models.RegisterRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format request tidak valid",
		})
		return
	}

	user, err := h.AuthService.Register(r.Context(), request)
	if err != nil {
		log.Printf("Register error: %v", err)

		switch {
		case errors.Is(err, services.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"message": err.Error(),
			})

		case errors.Is(err, services.ErrEmailAlreadyExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"message": "Email sudah terdaftar",
			})

		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"message": "Terjadi kesalahan saat registrasi",
			})
		}
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		log.Printf("Generate token error: %v", err)

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal membuat token autentikasi",
		})
		return
	}

	response := models.AuthResponse{
		Message: "Registrasi berhasil",
		User:    *user,
		Token:   token,
	}

	writeJSON(w, http.StatusCreated, response)
}

// Login menangani proses login user.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request models.LoginRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format request tidak valid",
		})
		return
	}

	user, err := h.AuthService.Login(r.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"message": err.Error(),
			})

		case errors.Is(err, services.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"message": "Email atau password salah",
			})

		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"message": "Terjadi kesalahan saat login",
			})
		}
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal membuat token autentikasi",
		})
		return
	}

	response := models.AuthResponse{
		Message: "Login berhasil",
		User:    *user,
		Token:   token,
	}

	writeJSON(w, http.StatusOK, response)
}

// writeJSON mengirim response dalam format JSON.
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}
