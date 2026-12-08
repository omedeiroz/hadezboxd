package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type DiaryEntry struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	UserID        uint       `gorm:"not null;uniqueIndex:idx_diary_user_tmdb,priority:1" json:"-"`
	TmdbID        int        `gorm:"not null;uniqueIndex:idx_diary_user_tmdb,priority:2" json:"tmdb_id"`
	Title         string     `gorm:"not null" json:"title"`
	OriginalTitle string     `json:"original_title"`
	ReleaseDate   string     `json:"release_date"`
	Year          *int       `json:"year"`
	PosterPath    string     `json:"poster_path"`
	BackdropPath  string     `json:"backdrop_path"`
	Overview      string     `json:"overview"`
	Director      string     `json:"director"`
	Genres        StringList `gorm:"type:text" json:"genres"`
	Runtime       *int       `json:"runtime"`
	Rating        *float64   `json:"rating"`
	Liked         bool       `gorm:"not null;default:false" json:"liked"`
	Review        string     `json:"review"`
	WatchedAt     string     `gorm:"not null;index" json:"watched_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	data, err := json.Marshal([]string(s))
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

func (s *StringList) Scan(value any) error {
	var raw []byte
	switch v := value.(type) {
	case nil:
		*s = StringList{}
		return nil
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("tipo inesperado para StringList: %T", value)
	}
	if len(raw) == 0 {
		*s = StringList{}
		return nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	if list == nil {
		list = []string{}
	}
	*s = list
	return nil
}

func (s StringList) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(s))
}

func YearFromDate(date string) *int {
	if len(date) < 4 {
		return nil
	}
	year, err := strconv.Atoi(date[:4])
	if err != nil || year <= 0 {
		return nil
	}
	return &year
}
