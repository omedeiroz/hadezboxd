package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:20;uniqueIndex;not null" json:"username"`
	Email        string    `gorm:"size:254;uniqueIndex;not null" json:"email"`
	DisplayName  string    `gorm:"size:50;not null;default:''" json:"display_name"`
	Bio          string    `gorm:"size:500;not null;default:''" json:"bio"`
	PasswordHash string    `gorm:"not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"-"`
}

// FavoriteFilm é um dos (até cinco) filmes favoritos exibidos no perfil.
type FavoriteFilm struct {
	ID          uint   `gorm:"primaryKey" json:"-"`
	UserID      uint   `gorm:"not null;uniqueIndex:idx_favorite_user_position,priority:1" json:"-"`
	Position    int    `gorm:"not null;uniqueIndex:idx_favorite_user_position,priority:2" json:"position"`
	TmdbID      int    `gorm:"not null" json:"tmdb_id"`
	Title       string `gorm:"size:300;not null" json:"title"`
	ReleaseDate string `json:"release_date"`
	Year        *int   `json:"year"`
	PosterPath  string `json:"poster_path"`
}

// Session guarda só o hash do token; o token em si fica apenas no cookie do navegador.
type Session struct {
	ID        uint      `gorm:"primaryKey"`
	TokenHash string    `gorm:"size:64;uniqueIndex;not null"`
	UserID    uint      `gorm:"not null;index"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time
}
