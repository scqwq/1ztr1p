package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type SavedJourney struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	UserID    uint           `gorm:"not null;index:idx_journey_owner_updated,priority:1"`
	Revision  int64          `gorm:"not null;default:0"`
	Workspace datatypes.JSON `gorm:"type:jsonb"`
	Payload   datatypes.JSON `gorm:"type:jsonb;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time `gorm:"index:idx_journey_owner_updated,priority:2,sort:desc"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}

// JourneyWrite records the rolling confirmation window for an account.
type JourneyWrite struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index:idx_journey_write,priority:1"`
	CreatedAt time.Time `gorm:"index:idx_journey_write,priority:2"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}
