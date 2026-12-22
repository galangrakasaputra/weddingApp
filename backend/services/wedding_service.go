package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"backend/models"
	"backend/repositories"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrWeddingInvalidInput = errors.New("data wedding tidak valid")
	ErrWeddingNotFound     = errors.New("wedding tidak ditemukan")
)

const (
	maxWeddingGalleryItems = 50
	maxWeddingEvents       = 20
	maxReligiousQuotes     = 20
	maxBankAccounts        = 10
)

type WeddingService struct {
	WeddingRepository *repositories.WeddingRepository
}

func NewWeddingService(
	weddingRepository *repositories.WeddingRepository,
) *WeddingService {
	return &WeddingService{
		WeddingRepository: weddingRepository,
	}
}

// ==========================================
// VALIDATION
// ==========================================

func validatePublicID(publicID string) error {
	parsedID, err := uuid.Parse(publicID)
	if err != nil || parsedID == uuid.Nil {
		return ErrWeddingInvalidInput
	}

	return nil
}

func validateWeddingRequest(
	groomBride models.GroomBride,
	events []models.WeddingEvent,
	gallery []models.GalleryItem,
	quotes []models.ReligiousQuote,
	accounts []models.BankAccount,
	songPath string,
) error {

	// Validasi pengantin pria
	groomName := strings.TrimSpace(groomBride.Groom.Name)
	if groomName == "" || len(groomName) > 150 {
		return fmt.Errorf("%w: nama pengantin pria wajib diisi maksimal 150 karakter", ErrWeddingInvalidInput)
	}

	// Validasi pengantin wanita
	brideName := strings.TrimSpace(groomBride.Bride.Name)
	if brideName == "" || len(brideName) > 150 {
		return fmt.Errorf("%w: nama pengantin wanita wajib diisi maksimal 150 karakter", ErrWeddingInvalidInput)
	}

	if len(groomBride.Groom.Nickname) > 100 {
		return fmt.Errorf("%w: nama panggilan pengantin pria maksimal 100 karakter", ErrWeddingInvalidInput)
	}

	if len(groomBride.Bride.Nickname) > 100 {
		return fmt.Errorf("%w: nama panggilan pengantin wanita maksimal 100 karakter", ErrWeddingInvalidInput)
	}

	if len(groomBride.Groom.Photo) > 255 || len(groomBride.Bride.Photo) > 255 {
		return fmt.Errorf("%w: path foto pengantin maksimal 255 karakter", ErrWeddingInvalidInput)
	}

	// Validasi galeri
	if len(gallery) > maxWeddingGalleryItems {
		return fmt.Errorf("%w: maksimal %d foto galeri", ErrWeddingInvalidInput, maxWeddingGalleryItems)
	}

	for i, item := range gallery {
		if strings.TrimSpace(item.Image) == "" || len(item.Image) > 255 {
			return fmt.Errorf("%w: path foto galeri ke-%d tidak valid", ErrWeddingInvalidInput, i+1)
		}

		if len(item.Caption) > 255 {
			return fmt.Errorf("%w: caption foto ke-%d maksimal 255 karakter", ErrWeddingInvalidInput, i+1)
		}
	}

	// Validasi kutipan
	if len(quotes) > maxReligiousQuotes {
		return fmt.Errorf("%w: maksimal %d kutipan", ErrWeddingInvalidInput, maxReligiousQuotes)
	}

	for i, quote := range quotes {
		if strings.TrimSpace(quote.Text) == "" {
			return fmt.Errorf("%w: teks kutipan ke-%d wajib diisi", ErrWeddingInvalidInput, i+1)
		}

		if len(quote.Text) > 5000 || len(quote.Location) > 150 {
			return fmt.Errorf("%w: data kutipan ke-%d terlalu panjang", ErrWeddingInvalidInput, i+1)
		}
	}

	// Validasi rekening
	if len(accounts) > maxBankAccounts {
		return fmt.Errorf("%w: maksimal %d rekening", ErrWeddingInvalidInput, maxBankAccounts)
	}

	for i, account := range accounts {
		if strings.TrimSpace(account.BankName) == "" ||
			strings.TrimSpace(account.AccountNumber) == "" ||
			strings.TrimSpace(account.AccountHolder) == "" {
			return fmt.Errorf("%w: informasi rekening ke-%d belum lengkap", ErrWeddingInvalidInput, i+1)
		}

		if len(account.BankName) > 100 ||
			len(account.AccountNumber) > 50 ||
			len(account.AccountHolder) > 150 {
			return fmt.Errorf("%w: informasi rekening ke-%d terlalu panjang", ErrWeddingInvalidInput, i+1)
		}
	}

	// Validasi jadwal acara
	if len(events) > maxWeddingEvents {
		return fmt.Errorf("%w: maksimal %d jadwal acara", ErrWeddingInvalidInput, maxWeddingEvents)
	}

	for i, event := range events {
		if strings.TrimSpace(event.Title) == "" {
			return fmt.Errorf("%w: judul acara ke-%d wajib diisi", ErrWeddingInvalidInput, i+1)
		}

		if len(event.Title) > 150 {
			return fmt.Errorf("%w: judul acara ke-%d maksimal 150 karakter", ErrWeddingInvalidInput, i+1)
		}

		if _, err := time.Parse("2006-01-02", event.Date); err != nil {
			return fmt.Errorf("%w: tanggal acara ke-%d harus menggunakan format YYYY-MM-DD", ErrWeddingInvalidInput, i+1)
		}

		start, err := time.Parse("15:04", event.StartTime)
		if err != nil {
			return fmt.Errorf("%w: jam mulai acara ke-%d harus menggunakan format HH:MM", ErrWeddingInvalidInput, i+1)
		}

		if event.EndTime != "" {
			end, err := time.Parse("15:04", event.EndTime)
			if err != nil || !end.After(start) {
				return fmt.Errorf("%w: jam selesai acara ke-%d harus setelah jam mulai", ErrWeddingInvalidInput, i+1)
			}
		}

		if event.Timezone != "" {
			if _, err := time.LoadLocation(event.Timezone); err != nil {
				return fmt.Errorf("%w: timezone acara ke-%d tidak valid", ErrWeddingInvalidInput, i+1)
			}
		}

		if len(event.LocationName) > 255 ||
			len(event.Address) > 500 ||
			len(event.MapsURL) > 1000 {
			return fmt.Errorf("%w: informasi lokasi acara ke-%d terlalu panjang", ErrWeddingInvalidInput, i+1)
		}

		if event.MapsURL != "" {
			parsedURL, err := url.ParseRequestURI(event.MapsURL)

			if err != nil ||
				(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
				parsedURL.Host == "" {
				return fmt.Errorf("%w: link maps acara ke-%d tidak valid", ErrWeddingInvalidInput, i+1)
			}
		}
	}

	// Validasi path lagu
	if len(songPath) > 255 {
		return fmt.Errorf("%w: path lagu maksimal 255 karakter", ErrWeddingInvalidInput)
	}

	return nil
}

// ==========================================
// CREATE WEDDING
// ==========================================

func (s *WeddingService) Create(
	ctx context.Context,
	userID int64,
	request *models.CreateWeddingRequest,
) (*models.Wedding, error) {

	if userID <= 0 {
		return nil, ErrWeddingInvalidInput
	}

	if request == nil {
		return nil, ErrWeddingInvalidInput
	}

	if err := validateWeddingRequest(
		request.GroomBride,
		request.Events,
		request.Gallery,
		request.ReligiousQuotes,
		request.BankAccounts,
		request.SongPath,
	); err != nil {
		return nil, err
	}

	request.GroomBride.Groom.Name = strings.TrimSpace(request.GroomBride.Groom.Name)
	request.GroomBride.Bride.Name = strings.TrimSpace(request.GroomBride.Bride.Name)

	return s.WeddingRepository.Create(ctx, userID, request)
}

// ==========================================
// GET WEDDING BY PUBLIC ID
// ==========================================

func (s *WeddingService) GetByID(
	ctx context.Context,
	publicID string,
	userID int64,
) (*models.Wedding, error) {

	if userID <= 0 || validatePublicID(publicID) != nil {
		return nil, ErrWeddingInvalidInput
	}

	wedding, err := s.WeddingRepository.FindByIDAndUserID(
		ctx,
		publicID,
		userID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWeddingNotFound
		}

		return nil, err
	}

	return wedding, nil
}

// ==========================================
// GET ALL WEDDINGS BY USER
// ==========================================

func (s *WeddingService) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]models.Wedding, error) {

	if userID <= 0 {
		return nil, ErrWeddingInvalidInput
	}

	return s.WeddingRepository.FindAllByUserID(ctx, userID)
}

// ==========================================
// UPDATE WEDDING
// ==========================================

func (s *WeddingService) Update(
	ctx context.Context,
	publicID string,
	userID int64,
	request *models.UpdateWeddingRequest,
) (*models.Wedding, error) {

	if userID <= 0 || validatePublicID(publicID) != nil {
		return nil, ErrWeddingInvalidInput
	}

	if request == nil {
		return nil, ErrWeddingInvalidInput
	}

	if err := validateWeddingRequest(
		request.GroomBride,
		request.Events,
		request.Gallery,
		request.ReligiousQuotes,
		request.BankAccounts,
		request.SongPath,
	); err != nil {
		return nil, err
	}

	request.GroomBride.Groom.Name = strings.TrimSpace(request.GroomBride.Groom.Name)
	request.GroomBride.Bride.Name = strings.TrimSpace(request.GroomBride.Bride.Name)

	wedding, err := s.WeddingRepository.Update(
		ctx,
		publicID,
		userID,
		request,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWeddingNotFound
		}

		return nil, err
	}

	return wedding, nil
}

// ==========================================
// DELETE WEDDING
// ==========================================

func (s *WeddingService) Delete(
	ctx context.Context,
	publicID string,
	userID int64,
) error {

	if userID <= 0 || validatePublicID(publicID) != nil {
		return ErrWeddingInvalidInput
	}

	err := s.WeddingRepository.Delete(
		ctx,
		publicID,
		userID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWeddingNotFound
		}

		return err
	}

	return nil
}
