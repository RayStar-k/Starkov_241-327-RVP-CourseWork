package models

import (
	"time"

	"github.com/google/uuid"
)

type MediaItemAdaptation struct {
	SourceID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"source_id"`
	AdaptationID uuid.UUID `gorm:"type:uuid;primaryKey" json:"adaptation_id"`
	RelationType string    `gorm:"not null;default:adaptation" json:"relation_type"`
	CreatedAt    time.Time `json:"created_at"`

	Source     *MediaItem `gorm:"foreignKey:SourceID;references:ID" json:"source,omitempty"`
	Adaptation *MediaItem `gorm:"foreignKey:AdaptationID;references:ID" json:"adaptation,omitempty"`
}
