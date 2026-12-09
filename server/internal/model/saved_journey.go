package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type SavedJourney struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	UserID    uint           `gorm:"not null;index:idx_journey_owner_updated,priority:1"`
	Payload   datatypes.JSON `gorm:"type:jsonb;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time `gorm:"index:idx_journey_owner_updated,priority:2,sort:desc"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}
