package models

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	FollowerID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"follower_id"`
	FollowingID uuid.UUID `gorm:"type:uuid;primaryKey" json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`

	Follower  *User `gorm:"foreignKey:FollowerID;references:ID" json:"follower,omitempty"`
	Following *User `gorm:"foreignKey:FollowingID;references:ID" json:"following,omitempty"`
}
