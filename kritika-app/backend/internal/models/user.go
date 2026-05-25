package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Username     string     `gorm:"uniqueIndex;not null" json:"username"`
	Nickname     string     `gorm:"not null" json:"nickname"`
	Email        string     `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string     `gorm:"not null" json:"-"`
	Role         string     `gorm:"default:user" json:"role"`
	IsBlocked    bool       `gorm:"default:false" json:"is_blocked"`
	AvatarURL    *string    `json:"avatar_url"`
	Bio          *string    `json:"bio"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Reviews   []Review       `gorm:"foreignKey:UserID" json:"-"`
	Followers []Subscription `gorm:"foreignKey:FollowingID" json:"-"`
	Following []Subscription `gorm:"foreignKey:FollowerID" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
