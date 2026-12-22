package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"
	"backend/services"

	"github.com/google/uuid"
)

type WeddingHandler struct {
	WeddingService *services.WeddingService
}

func NewWeddingHandler(weddingService *services.WeddingService) *WeddingHandler {
	return &WeddingHandler{
		WeddingService: weddingService,
	}
}

// ==========================================
// HELPER
// ==========================================

// Mengambil user ID dari JWT context.
func getWeddingUserID(r *http.Request) (int64, error) {
	userIDValue := r.Context().Value(middleware.UserIDContextKey)

	userIDString, ok := userIDValue.(string)
	if !ok || userIDString == "" {
		return 0, errors.New("user ID tidak ditemukan")
	}

	userID, err := strconv.ParseInt(userIDString, 10, 64)
	if err != nil || userID <= 0 {
		return 0, errors.New("user ID tidak valid")
	}

	return userID, nil
}

// Mengambil public UUID wedding dari URL.
func getWeddingPublicID(r *http.Request) (string, error) {
	publicID := r.PathValue("id")

	parsedID, err := uuid.Parse(publicID)
	if err != nil || parsedID == uuid.Nil {
		return "", errors.New("wedding UUID tidak valid")
	}

	return parsedID.String(), nil
}

// Membaca JSON request dengan batas ukuran.
func decodeWeddingJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination interface{},
) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	// Pastikan hanya ada satu objek JSON dalam request.
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request harus berisi satu objek JSON")
	}

	return nil
}

// Menangani error dari WeddingService.
func (h *WeddingHandler) handleWeddingError(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, services.ErrWeddingInvalidInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": err.Error(),
		})

	case errors.Is(err, services.ErrWeddingNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Wedding tidak ditemukan",
		})

	default:
		log.Printf("Wedding error: %v", err)

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Terjadi kesalahan pada server",
		})
	}
}

// ==========================================
// CREATE WEDDING
// POST /api/weddings
// ==========================================

func (h *WeddingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := getWeddingUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	var request models.CreateWeddingRequest

	if err := decodeWeddingJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format request JSON tidak valid",
		})
		return
	}

	wedding, err := h.WeddingService.Create(
		r.Context(),
		userID,
		&request,
	)

	if err != nil {
		h.handleWeddingError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Wedding berhasil dibuat",
		"wedding": wedding,
	})
}

// ==========================================
// GET ALL WEDDINGS
// GET /api/weddings
// ==========================================

func (h *WeddingHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, err := getWeddingUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	weddings, err := h.WeddingService.GetAllByUserID(
		r.Context(),
		userID,
	)

	if err != nil {
		h.handleWeddingError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "Daftar wedding berhasil diambil",
		"total":    len(weddings),
		"weddings": weddings,
	})
}

// ==========================================
// GET WEDDING BY PUBLIC ID
// GET /api/weddings/{id}
// ==========================================

func (h *WeddingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, err := getWeddingUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	publicID, err := getWeddingPublicID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Wedding UUID tidak valid",
		})
		return
	}

	wedding, err := h.WeddingService.GetByID(
		r.Context(),
		publicID,
		userID,
	)

	if err != nil {
		h.handleWeddingError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Detail wedding berhasil diambil",
		"wedding": wedding,
	})
}

// ==========================================
// UPDATE WEDDING
// PUT /api/weddings/{id}
// ==========================================

func (h *WeddingHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, err := getWeddingUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	publicID, err := getWeddingPublicID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Wedding UUID tidak valid",
		})
		return
	}

	var request models.UpdateWeddingRequest

	if err := decodeWeddingJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format request JSON tidak valid",
		})
		return
	}

	wedding, err := h.WeddingService.Update(
		r.Context(),
		publicID,
		userID,
		&request,
	)

	if err != nil {
		h.handleWeddingError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Wedding berhasil diperbarui",
		"wedding": wedding,
	})
}

// ==========================================
// DELETE WEDDING
// DELETE /api/weddings/{id}
// ==========================================

func (h *WeddingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, err := getWeddingUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Unauthorized",
		})
		return
	}

	publicID, err := getWeddingPublicID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Wedding UUID tidak valid",
		})
		return
	}

	err = h.WeddingService.Delete(
		r.Context(),
		publicID,
		userID,
	)

	if err != nil {
		h.handleWeddingError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Wedding berhasil dihapus",
	})
}
