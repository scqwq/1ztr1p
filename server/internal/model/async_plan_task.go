package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// AsyncPlanTask stores asynchronous planning task history for a user.
type AsyncPlanTask struct {
	AsyncID        uuid.UUID      `gorm:"type:UUID;primaryKey" json:"async_id"`
	UserID         uint           `gorm:"not null;index:idx_async_plan_tasks_user_updated,priority:1" json:"user_id"`
	ConversationID *uuid.UUID     `gorm:"type:UUID;index:idx_async_plan_tasks_conversation" json:"conversation_id,omitempty"`
	Title          string         `gorm:"type:VARCHAR(255);not null" json:"title"`
	Prompt         string         `gorm:"type:TEXT;not null" json:"prompt"`
	RequestPayload datatypes.JSON `gorm:"type:JSONB;not null;default:'{}'" json:"request_payload"`
	PlanType       string         `gorm:"type:VARCHAR(64);not null;default:'async_plan'" json:"plan_type"`
	Status         string         `gorm:"type:VARCHAR(32);not null;index:idx_async_plan_tasks_status" json:"status"`
	Chunks         datatypes.JSON `gorm:"type:JSONB;not null;default:'[]'" json:"chunks"`
	Result         string         `gorm:"type:TEXT;not null;default:''" json:"result"`
	PhaseSummaries datatypes.JSON `gorm:"type:JSONB;not null;default:'[]'" json:"phase_summaries"`
	CurrentSummary string         `gorm:"type:TEXT;not null;default:''" json:"current_summary"`
	Error          datatypes.JSON `gorm:"type:JSONB" json:"error,omitempty"`
	CreatedAt      time.Time      `gorm:"autoCreateTime;type:TIMESTAMPTZ" json:"created_at"`
	StartedAt      *time.Time     `gorm:"type:TIMESTAMPTZ" json:"started_at,omitempty"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime;type:TIMESTAMPTZ;index:idx_async_plan_tasks_user_updated,priority:2,sort:desc" json:"updated_at"`
	CompletedAt    *time.Time     `gorm:"type:TIMESTAMPTZ" json:"completed_at,omitempty"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	User         User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"-"`
	Conversation *Conversation `gorm:"foreignKey:ConversationID;references:ConversationID;constraint:OnDelete:SET NULL;" json:"-"`
}
