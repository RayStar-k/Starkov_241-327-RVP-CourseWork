package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReviewLike struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	ReviewID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"review_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (rl *ReviewLike) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&Review{}).Where("id = ?", rl.ReviewID).
		UpdateColumn("likes_count", gorm.Expr("likes_count + 1")).Error
}

func (rl *ReviewLike) AfterDelete(tx *gorm.DB) error {
	return tx.Model(&Review{}).Where("id = ?", rl.ReviewID).
		UpdateColumn("likes_count", gorm.Expr("GREATEST(likes_count - 1, 0)")).Error
}
