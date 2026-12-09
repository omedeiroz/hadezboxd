package models

import "time"

// WatchlistItem é um filme na lista "Quero assistir". Sai da lista sozinho quando o filme
// entra no diário.
type WatchlistItem struct {
	ID            uint      `gorm:"primaryKey" json:"-"`
	UserID        uint      `gorm:"not null;uniqueIndex:idx_watchlist_user_tmdb,priority:1" json:"-"`
	TmdbID        int       `gorm:"not null;uniqueIndex:idx_watchlist_user_tmdb,priority:2" json:"tmdb_id"`
	Title         string    `gorm:"size:300;not null" json:"title"`
	OriginalTitle string    `gorm:"size:300;not null;default:''" json:"original_title"`
	ReleaseDate   string    `gorm:"not null;default:''" json:"release_date"`
	Year          *int      `json:"year"`
	PosterPath    string    `gorm:"not null;default:''" json:"poster_path"`
	CreatedAt     time.Time `gorm:"index" json:"added_at"`
}
