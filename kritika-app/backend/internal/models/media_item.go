package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaItem struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Type          string     `gorm:"not null" json:"type"`
	Title         string     `gorm:"not null" json:"title"`
	OriginalTitle *string    `json:"original_title"`
	GenreID       *uuid.UUID `gorm:"type:uuid" json:"genre_id"`
	AuthorID      *uuid.UUID `gorm:"type:uuid" json:"author_id"`
	Year          int        `gorm:"not null" json:"year"`
	Description   *string    `json:"description"`
	CoverURL      *string    `json:"cover_url"`
	AvgRating     float64    `gorm:"default:0" json:"avg_rating"`
	ReviewsCount  int        `gorm:"default:0" json:"reviews_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Genre   *Genre   `gorm:"foreignKey:GenreID" json:"genre,omitempty"`
	Author  *Author  `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Reviews []Review `gorm:"foreignKey:MediaItemID" json:"-"`
}

func (m *MediaItem) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}
