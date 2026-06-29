package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// 会话实体
type Conversation struct {
	ConversationID uuid.UUID      `gorm:"type:UUID;primaryKey;default:gen_random_uuid()" json:"conversation_id"`
	UserID         uint           `gorm:"not null;index:idx_user_updated,priority:1" json:"user_id"`
	Title          string         `gorm:"type:VARCHAR(255);default:''" json:"title"`
	CreatedAt      time.Time      `gorm:"autoCreateTime;type:TIMESTAMPTZ" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime;type:TIMESTAMPTZ;index:idx_user_updated,priority:2,sort:desc" json:"updated_at"`
	Metadata       datatypes.JSON `gorm:"type:JSONB;default:'{}'" json:"metadata"`

	// 外键约束
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"-"`
}

// 具体历史
type Message struct {
	ConversationID uuid.UUID `gorm:"type:UUID;not null;index:idx_conversation_seq,priority:1" json:"conversation_id"`
	MessageID      uuid.UUID `gorm:"type:UUID;primaryKey;default:gen_random_uuid()" json:"message_id"`
	Seq            int64     `gorm:"column:seq;not null;index:idx_conversation_seq,priority:2,sort:asc" json:"seq"`
	Role           string    `gorm:"type:VARCHAR(32);not null" json:"role"`
	Content        string    `gorm:"type:TEXT;not null" json:"content"`
	CreatedAt      time.Time `gorm:"autoCreateTime;type:TIMESTAMP" json:"created_at"`
	TokenUsage     *int      `gorm:"type:INT;default:null" json:"token_usage,omitempty"` // 可选字段，用指针处理 null

	// 外键约束
	Conversation Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE;" json:"-"`
}

// 工具调用记录
type ToolCall struct {
	ConversationID uuid.UUID `gorm:"type:UUID;not null;index:idx_tool_call_seq,priority:1" json:"conversation_id"`
	ToolCallID     uuid.UUID `gorm:"type:UUID;primaryKey;default:gen_random_uuid()" json:"tool_call_id"`
	Seq            int64     `gorm:"column:seq;not null;index:idx_tool_call_seq,priority:2,sort:asc" json:"seq"`
	CallID         string    `gorm:"type:VARCHAR(255);not null;index" json:"call_id"`
	Name           string    `gorm:"type:VARCHAR(255);not null" json:"name"`
	Arguments      string    `gorm:"type:TEXT;default:''" json:"arguments"`
	CallResult     string    `gorm:"type:TEXT;default:''" json:"call_result"`
	CreatedAt      time.Time `gorm:"autoCreateTime;type:TIMESTAMP" json:"created_at"`

	Conversation Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE;" json:"-"`
}
