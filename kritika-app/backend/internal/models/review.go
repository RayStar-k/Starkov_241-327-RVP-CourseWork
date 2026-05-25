package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Review struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	MediaItemID uuid.UUID `gorm:"type:uuid;not null" json:"media_item_id"`
	Rating      int       `gorm:"check:rating >= 1 AND rating <= 10;not null" json:"rating"`
	Body        string    `gorm:"not null" json:"body"`
	IsSpoiler   bool      `gorm:"default:false" json:"is_spoiler"`
	Status      string    `gorm:"default:'pending';not null" json:"status"`
	LikesCount  int       `gorm:"default:0" json:"likes_count"`
	IsLiked     bool      `gorm:"-" json:"is_liked"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User      *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	MediaItem *MediaItem `gorm:"foreignKey:MediaItemID" json:"media_item,omitempty"`
	Tags      []Tag      `gorm:"many2many:review_tags;" json:"tags,omitempty"`
}

func (r *Review) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (r *Review) AfterCreate(tx *gorm.DB) error {
	return updateMediaStats(tx, r.MediaItemID)
}

func (r *Review) AfterUpdate(tx *gorm.DB) error {
	return updateMediaStats(tx, r.MediaItemID)
}

func (r *Review) AfterDelete(tx *gorm.DB) error {
	return updateMediaStats(tx, r.MediaItemID)
}

func updateMediaStats(tx *gorm.DB, mediaItemID uuid.UUID) error {
	return tx.Exec(`
		UPDATE media_items
		SET avg_rating = COALESCE((SELECT ROUND(AVG(rating)::numeric, 1) FROM reviews WHERE media_item_id = ? AND status = 'approved'), 0),
		    reviews_count = (SELECT COUNT(*) FROM reviews WHERE media_item_id = ? AND status = 'approved')
		WHERE id = ?
	`, mediaItemID, mediaItemID, mediaItemID).Error
}
