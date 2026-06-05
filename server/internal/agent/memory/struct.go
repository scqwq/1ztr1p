package memory

import (
	"errors"
	"time"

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
	CreatedAt      time.Time `json:"created_at"`
	TokenUsage     *int      `json:"token_usage,omitempty"`
}

type Store struct {
	db *gorm.DB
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
