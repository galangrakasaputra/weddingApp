package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WeddingRepository struct {
	DB *pgxpool.Pool
}

func NewWeddingRepository(db *pgxpool.Pool) *WeddingRepository {
	return &WeddingRepository{
		DB: db,
	}
}

// Helper untuk mengubah data Go menjadi JSON.
func marshalJSON(value interface{}) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("gagal mengubah data menjadi JSON: %w", err)
	}

	return string(data), nil
}

// Helper untuk mengisi data Wedding dari hasil query.
func scanWedding(row pgx.Row) (*models.Wedding, error) {
	var wedding models.Wedding

	var groomBrideJSON []byte
	var parentsJSON []byte
	var galleryJSON []byte
	var religiousQuotesJSON []byte
	var bankAccountsJSON []byte
	var eventsJSON []byte

	err := row.Scan(
		&wedding.ID,
		&wedding.PublicID,
		&wedding.UserID,
		&groomBrideJSON,
		&parentsJSON,
		&wedding.OpeningText,
		&galleryJSON,
		&religiousQuotesJSON,
		&bankAccountsJSON,
		&wedding.SongPath,
		&eventsJSON,
		&wedding.ClosingText,
		&wedding.Status,
		&wedding.CreatedAt,
		&wedding.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(groomBrideJSON, &wedding.GroomBride); err != nil {
		return nil, fmt.Errorf("gagal membaca data pengantin: %w", err)
	}

	if err := json.Unmarshal(parentsJSON, &wedding.Parents); err != nil {
		return nil, fmt.Errorf("gagal membaca data orang tua: %w", err)
	}

	if err := json.Unmarshal(galleryJSON, &wedding.Gallery); err != nil {
		return nil, fmt.Errorf("gagal membaca galeri: %w", err)
	}

	if err := json.Unmarshal(religiousQuotesJSON, &wedding.ReligiousQuotes); err != nil {
		return nil, fmt.Errorf("gagal membaca kutipan: %w", err)
	}

	if err := json.Unmarshal(bankAccountsJSON, &wedding.BankAccounts); err != nil {
		return nil, fmt.Errorf("gagal membaca rekening: %w", err)
	}

	if err := json.Unmarshal(eventsJSON, &wedding.Events); err != nil {
		return nil, fmt.Errorf("gagal membaca jadwal acara: %w", err)
	}

	return &wedding, nil
}

// CREATE WEDDING
func (r *WeddingRepository) Create(
	ctx context.Context,
	userID int64,
	request *models.CreateWeddingRequest,
) (*models.Wedding, error) {

	groomBrideJSON, err := marshalJSON(request.GroomBride)
	if err != nil {
		return nil, err
	}

	parentsJSON, err := marshalJSON(request.Parents)
	if err != nil {
		return nil, err
	}

	gallery := request.Gallery
	if gallery == nil {
		gallery = []models.GalleryItem{}
	}

	galleryJSON, err := marshalJSON(gallery)
	if err != nil {
		return nil, err
	}

	quotes := request.ReligiousQuotes
	if quotes == nil {
		quotes = []models.ReligiousQuote{}
	}

	religiousQuotesJSON, err := marshalJSON(quotes)
	if err != nil {
		return nil, err
	}

	accounts := request.BankAccounts
	if accounts == nil {
		accounts = []models.BankAccount{}
	}

	bankAccountsJSON, err := marshalJSON(accounts)
	if err != nil {
		return nil, err
	}

	events := request.Events
	if events == nil {
		events = []models.WeddingEvent{}
	}

	eventsJSON, err := marshalJSON(events)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO weddings (
			user_id,
			groom_bride,
			parents,
			opening_text,
			gallery,
			religious_quotes,
			bank_accounts,
			song_path,
			events,
			closing_text
		)
		VALUES (
			$1, $2::jsonb, $3::jsonb, $4,
			$5::jsonb, $6::jsonb, $7::jsonb,
			$8, $9::jsonb, $10
		)
		RETURNING
			id, public_id, user_id, groom_bride, parents,
			opening_text, gallery, religious_quotes,
			bank_accounts, song_path, events,
			closing_text, status, created_at, updated_at
	`

	wedding, err := scanWedding(r.DB.QueryRow(
		ctx,
		query,
		userID,
		groomBrideJSON,
		parentsJSON,
		request.OpeningText,
		galleryJSON,
		religiousQuotesJSON,
		bankAccountsJSON,
		request.SongPath,
		eventsJSON,
		request.ClosingText,
	))

	if err != nil {
		return nil, fmt.Errorf("gagal membuat wedding: %w", err)
	}

	return wedding, nil
}

// FIND WEDDING BERDASARKAN PUBLIC ID DAN USER ID
func (r *WeddingRepository) FindByIDAndUserID(
	ctx context.Context,
	publicID string,
	userID int64,
) (*models.Wedding, error) {

	query := `
		SELECT
			id, public_id, user_id, groom_bride, parents,
			opening_text, gallery, religious_quotes,
			bank_accounts, song_path, events,
			closing_text, status, created_at, updated_at
		FROM weddings
		WHERE public_id = $1 AND user_id = $2
	`

	wedding, err := scanWedding(
		r.DB.QueryRow(ctx, query, publicID, userID),
	)

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil wedding: %w", err)
	}

	return wedding, nil
}

// GET ALL WEDDINGS MILIK USER
func (r *WeddingRepository) FindAllByUserID(
	ctx context.Context,
	userID int64,
) ([]models.Wedding, error) {

	query := `
		SELECT
			id, public_id, user_id, groom_bride, parents,
			opening_text, gallery, religious_quotes,
			bank_accounts, song_path, events,
			closing_text, status, created_at, updated_at
		FROM weddings
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar wedding: %w", err)
	}
	defer rows.Close()

	weddings := make([]models.Wedding, 0)

	for rows.Next() {
		wedding, err := scanWedding(rows)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca wedding: %w", err)
		}

		weddings = append(weddings, *wedding)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query: %w", err)
	}

	return weddings, nil
}

// UPDATE WEDDING
func (r *WeddingRepository) Update(
	ctx context.Context,
	publicID string,
	userID int64,
	request *models.UpdateWeddingRequest,
) (*models.Wedding, error) {

	groomBrideJSON, err := marshalJSON(request.GroomBride)
	if err != nil {
		return nil, err
	}

	parentsJSON, err := marshalJSON(request.Parents)
	if err != nil {
		return nil, err
	}

	gallery := request.Gallery
	if gallery == nil {
		gallery = []models.GalleryItem{}
	}

	galleryJSON, err := marshalJSON(gallery)
	if err != nil {
		return nil, err
	}

	quotes := request.ReligiousQuotes
	if quotes == nil {
		quotes = []models.ReligiousQuote{}
	}

	religiousQuotesJSON, err := marshalJSON(quotes)
	if err != nil {
		return nil, err
	}

	accounts := request.BankAccounts
	if accounts == nil {
		accounts = []models.BankAccount{}
	}

	bankAccountsJSON, err := marshalJSON(accounts)
	if err != nil {
		return nil, err
	}

	events := request.Events
	if events == nil {
		events = []models.WeddingEvent{}
	}

	eventsJSON, err := marshalJSON(events)
	if err != nil {
		return nil, err
	}

	query := `
		UPDATE weddings
		SET
			groom_bride = $1::jsonb,
			parents = $2::jsonb,
			opening_text = $3,
			gallery = $4::jsonb,
			religious_quotes = $5::jsonb,
			bank_accounts = $6::jsonb,
			song_path = $7,
			events = $8::jsonb,
			closing_text = $9,
			updated_at = CURRENT_TIMESTAMP
		WHERE public_id = $10 AND user_id = $11
		RETURNING
			id, public_id, user_id, groom_bride, parents,
			opening_text, gallery, religious_quotes,
			bank_accounts, song_path, events,
			closing_text, status, created_at, updated_at
	`

	wedding, err := scanWedding(r.DB.QueryRow(
		ctx,
		query,
		groomBrideJSON,
		parentsJSON,
		request.OpeningText,
		galleryJSON,
		religiousQuotesJSON,
		bankAccountsJSON,
		request.SongPath,
		eventsJSON,
		request.ClosingText,
		publicID,
		userID,
	))

	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui wedding: %w", err)
	}

	return wedding, nil
}

// DELETE WEDDING
func (r *WeddingRepository) Delete(
	ctx context.Context,
	publicID string,
	userID int64,
) error {

	query := `
		DELETE FROM weddings
		WHERE public_id = $1 AND user_id = $2
	`

	result, err := r.DB.Exec(ctx, query, publicID, userID)
	if err != nil {
		return fmt.Errorf("gagal menghapus wedding: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
