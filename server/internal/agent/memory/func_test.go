package memory

import (
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/google/uuid"
)

func TestGetOrCreateCreatesConversationForProvidedUUID(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{})

	store, err := NewStore(db)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := model.User{
		Username:     "memory-test-user-" + uuid.NewString(),
		PasswordHash: "hashed-password",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	conversationID := uuid.NewString()
	session, err := store.GetOrCreate(user.ID, &conversationID)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if session == nil {
		t.Fatal("GetOrCreate() returned nil session")
	}
	if session.ID.String() != conversationID {
		t.Fatalf("session id = %q, want %q", session.ID.String(), conversationID)
	}

	var conversation model.Conversation
	if err := db.Where("conversation_id = ?", conversationID).First(&conversation).Error; err != nil {
		t.Fatalf("query conversation: %v", err)
	}
	if conversation.UserID != user.ID {
		t.Fatalf("conversation user_id = %d, want %d", conversation.UserID, user.ID)
	}
}
