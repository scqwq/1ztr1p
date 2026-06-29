package memory

import (
	"errors"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrConversationNotFound     = errors.New("conversation not found")
	ErrConversationAccessDenied = errors.New("conversation access denied")
)

// LocalMessage is the local DTO used by the agent layer.
type LocalMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	Seq            int64     `json:"seq"`
	CreatedAt      time.Time `json:"created_at"`
	TokenUsage     *int      `json:"token_usage,omitempty"`
	ToolCallID     string    `json:"tool_call_id,omitempty"`
	ToolName       string    `json:"tool_name,omitempty"`
	ToolArguments  string    `json:"tool_arguments,omitempty"`
	CallResult     string    `json:"call_result,omitempty"`
}

type Store struct {
	db              *gorm.DB
	historyCache    database.ConversationHistoryCache
	cacheMaxEntries int
}

type chatRequestContextKey struct{}

type sessionContextKey struct{}

type ChatRequestMeta struct {
	UserID         uint
	ConversationID *string
}

type ConversationMemory struct {
	store *Store
}

type Session struct {
	ID        uuid.UUID
	userID    uint
	title     string
	createdAt time.Time
	updatedAt time.Time
	store     *Store
}
