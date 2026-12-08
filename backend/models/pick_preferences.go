package models

import "time"

// PickPreferences guarda as preferências permanentes do sorteio. Uma linha por usuário,
// criada só quando a pessoa salva algo; sem linha, vale "todas as épocas".
// As respostas do questionário de cada sorteio NÃO ficam aqui: elas são temporárias.
type PickPreferences struct {
	UserID uint `gorm:"primaryKey" json:"-"`
	// modern | modern_open | all | classics | custom
	Era        string    `gorm:"size:20;not null;default:'all'" json:"era"`
	YearFrom   *int      `json:"year_from"`
	YearTo     *int      `json:"year_to"`
	YearStrict bool      `gorm:"not null;default:false" json:"year_strict"`
	UpdatedAt  time.Time `json:"-"`
}
