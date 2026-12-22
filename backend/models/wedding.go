package models

import (
	"encoding/json"
	"time"
)

// Status undangan
const (
	WeddingStatusDraft     = "draft"
	WeddingStatusPublished = "published"
)

// Data pengantin pria dan wanita
type GroomBride struct {
	Groom Person `json:"groom"`
	Bride Person `json:"bride"`
}

// Informasi masing-masing pengantin
type Person struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	Photo    string `json:"photo"`
}

// Data orang tua kedua pengantin
type WeddingParents struct {
	Groom ParentsDetail `json:"groom"`
	Bride ParentsDetail `json:"bride"`
}

// Informasi orang tua
type ParentsDetail struct {
	Father string `json:"father"`
	Mother string `json:"mother"`
}

// Data galeri foto
type GalleryItem struct {
	Image   string `json:"image"`
	Caption string `json:"caption"`
}

// Kutipan berdasarkan kepercayaan
type ReligiousQuote struct {
	Text     string `json:"text"`
	Location string `json:"location"`
}

// Informasi rekening pengantin
type BankAccount struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

// Jadwal acara pernikahan
type WeddingEvent struct {
	Title        string `json:"title"`
	Date         string `json:"date"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
	Timezone     string `json:"timezone"`
	LocationName string `json:"location_name"`
	Address      string `json:"address"`
	MapsURL      string `json:"maps_url"`
}

// Model utama Wedding
type Wedding struct {
	ID       int64  `json:"-"`
	PublicID string `json:"public_id"`
	UserID   int64  `json:"-"`

	GroomBride      GroomBride       `json:"groom_bride"`
	Parents         WeddingParents   `json:"parents"`
	OpeningText     string           `json:"opening_text"`
	Gallery         []GalleryItem    `json:"gallery"`
	ReligiousQuotes []ReligiousQuote `json:"religious_quotes"`
	BankAccounts    []BankAccount    `json:"bank_accounts"`
	SongPath        string           `json:"song_path"`
	Events          []WeddingEvent   `json:"events"`
	ClosingText     string           `json:"closing_text"`

	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Request untuk membuat Wedding
type CreateWeddingRequest struct {
	GroomBride      GroomBride       `json:"groom_bride"`
	Parents         WeddingParents   `json:"parents"`
	OpeningText     string           `json:"opening_text"`
	Gallery         []GalleryItem    `json:"gallery"`
	ReligiousQuotes []ReligiousQuote `json:"religious_quotes"`
	BankAccounts    []BankAccount    `json:"bank_accounts"`
	SongPath        string           `json:"song_path"`
	Events          []WeddingEvent   `json:"events"`
	ClosingText     string           `json:"closing_text"`
}

// Request untuk memperbarui Wedding
type UpdateWeddingRequest struct {
	GroomBride      GroomBride       `json:"groom_bride"`
	Parents         WeddingParents   `json:"parents"`
	OpeningText     string           `json:"opening_text"`
	Gallery         []GalleryItem    `json:"gallery"`
	ReligiousQuotes []ReligiousQuote `json:"religious_quotes"`
	BankAccounts    []BankAccount    `json:"bank_accounts"`
	SongPath        string           `json:"song_path"`
	Events          []WeddingEvent   `json:"events"`
	ClosingText     string           `json:"closing_text"`
}

// Helper untuk konversi data menjadi JSON
func ToJSON(value interface{}) ([]byte, error) {
	return json.Marshal(value)
}
