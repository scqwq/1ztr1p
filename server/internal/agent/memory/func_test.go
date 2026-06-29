package memory

import (
	"context"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func createTestUser(t *testing.T, db *gorm.DB) model.User {
	t.Helper()
	user := model.User{
		Username:     "memory-test-user-" + uuid.NewString()[:8],
		PasswordHash: "hashed-password",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func createTestConversation(t *testing.T, db *gorm.DB, userID uint, title string) uuid.UUID {
	t.Helper()
	conv := model.Conversation{UserID: userID, Title: title}
	if err := db.Create(&conv).Error; err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	return conv.ConversationID
}

func TestGetOrCreateCreatesConversationForProvidedUUID(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})

	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)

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

func TestSessionSetTitle(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})
	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	convID := createTestConversation(t, db, user.ID, "original title")

	session, err := store.GetOrCreate(user.ID, func() *string { s := convID.String(); return &s }())
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if err := session.SetTitle("new title"); err != nil {
		t.Fatalf("SetTitle() error = %v", err)
	}
	if session.Title() != "new title" {
		t.Fatalf("session title = %q, want %q", session.Title(), "new title")
	}

	var conv model.Conversation
	if err := db.Where("conversation_id = ?", convID).First(&conv).Error; err != nil {
		t.Fatalf("query conversation: %v", err)
	}
	if conv.Title != "new title" {
		t.Fatalf("db title = %q, want %q", conv.Title, "new title")
	}
}

func TestGetMessagesMergesMessagesAndToolCallsBySeq(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})

	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	session, err := store.GetOrCreate(user.ID, nil)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	baseTime := time.Now().UTC()
	if err := session.Append(&LocalMessage{
		Role:      string(schema.User),
		Content:   "where should I go",
		CreatedAt: baseTime,
	}); err != nil {
		t.Fatalf("append user message: %v", err)
	}

	toolCall := schema.ToolCall{
		ID:   "call_city_search",
		Type: "function",
		Function: schema.FunctionCall{
			Name:      "city-search",
			Arguments: `{"city":"shanghai"}`,
		},
	}
	if err := session.AppendToolCall(toolCall); err != nil {
		t.Fatalf("append tool call: %v", err)
	}

	if err := session.AppendTool(&LocalMessage{
		Role:          string(schema.Tool),
		Content:       `{"location_id":"101020100"}`,
		ToolCallID:    "call_city_search",
		ToolName:      "city-search",
		ToolArguments: `{"city":"shanghai"}`,
		CreatedAt:     baseTime.Add(time.Second),
	}); err != nil {
		t.Fatalf("append tool result: %v", err)
	}

	if err := session.Append(&LocalMessage{
		Role:      string(schema.Assistant),
		Content:   "I found Shanghai for you.",
		CreatedAt: baseTime.Add(2 * time.Second),
	}); err != nil {
		t.Fatalf("append assistant message: %v", err)
	}

	messages, err := session.GetMessages()
	if err != nil {
		t.Fatalf("GetMessages() error = %v", err)
	}

	if len(messages) != 3 {
		t.Fatalf("GetMessages() len = %d, want 3", len(messages))
	}

	if messages[0].Role != string(schema.User) || messages[0].Seq != 1 {
		t.Fatalf("messages[0] = %+v, want first user message with seq 1", messages[0])
	}
	if messages[1].Role != string(schema.Tool) || messages[1].Seq != 2 {
		t.Fatalf("messages[1] = %+v, want tool message with seq 2", messages[1])
	}
	if messages[1].ToolCallID != "call_city_search" || messages[1].ToolName != "city-search" {
		t.Fatalf("messages[1] tool fields = %+v, want tool call metadata", messages[1])
	}
	if messages[2].Role != string(schema.Assistant) || messages[2].Seq != 3 {
		t.Fatalf("messages[2] = %+v, want assistant message with seq 3", messages[2])
	}
}

func TestDeleteConversation(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})
	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	convID := createTestConversation(t, db, user.ID, "to delete")

	msg := model.Message{ConversationID: convID, Seq: 1, Role: "user", Content: "hello"}
	if err := db.Create(&msg).Error; err != nil {
		t.Fatalf("create message: %v", err)
	}
	call := model.ToolCall{ConversationID: convID, Seq: 2, CallID: "call_delete", Name: "tool", Arguments: `{}`, CallResult: `{}`}
	if err := db.Create(&call).Error; err != nil {
		t.Fatalf("create tool call: %v", err)
	}

	if err := store.DeleteConversation(convID, user.ID); err != nil {
		t.Fatalf("DeleteConversation() error = %v", err)
	}

	var count int64
	db.Model(&model.Conversation{}).Where("conversation_id = ?", convID).Count(&count)
	if count != 0 {
		t.Fatalf("conversation still exists after delete")
	}
	db.Model(&model.Message{}).Where("conversation_id = ?", convID).Count(&count)
	if count != 0 {
		t.Fatalf("messages still exist after delete")
	}
	db.Model(&model.ToolCall{}).Where("conversation_id = ?", convID).Count(&count)
	if count != 0 {
		t.Fatalf("tool calls still exist after delete")
	}
}

func TestDeleteConversationAccessDenied(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})
	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	owner := createTestUser(t, db)
	other := createTestUser(t, db)
	convID := createTestConversation(t, db, owner.ID, "owner's conv")

	err = store.DeleteConversation(convID, other.ID)
	if err != ErrConversationAccessDenied {
		t.Fatalf("DeleteConversation() error = %v, want ErrConversationAccessDenied", err)
	}
}

func TestDeleteConversationNotFound(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})
	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	err = store.DeleteConversation(uuid.New(), user.ID)
	if err != ErrConversationNotFound {
		t.Fatalf("DeleteConversation() error = %v, want ErrConversationNotFound", err)
	}
}

func TestGetMessagesPaginatedIncludesToolCalls(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})
	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	session, err := store.GetOrCreate(user.ID, nil)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if err := session.Append(&LocalMessage{Role: string(schema.User), Content: "hello"}); err != nil {
		t.Fatalf("append user message: %v", err)
	}
	if err := session.AppendToolCall(schema.ToolCall{
		ID:   "call_weather",
		Type: "function",
		Function: schema.FunctionCall{
			Name:      "get-weather",
			Arguments: `{"city":"beijing"}`,
		},
	}); err != nil {
		t.Fatalf("append tool call: %v", err)
	}
	if err := session.AppendTool(&LocalMessage{
		Role:          string(schema.Tool),
		Content:       `{"temp":"31"}`,
		ToolCallID:    "call_weather",
		ToolName:      "get-weather",
		ToolArguments: `{"city":"beijing"}`,
	}); err != nil {
		t.Fatalf("append tool result: %v", err)
	}
	if err := session.Append(&LocalMessage{Role: string(schema.Assistant), Content: "done"}); err != nil {
		t.Fatalf("append assistant message: %v", err)
	}

	msgs, total, err := session.GetMessagesPaginated(1, 1)
	if err != nil {
		t.Fatalf("GetMessagesPaginated() error = %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(msgs) != 1 {
		t.Fatalf("page count = %d, want 1", len(msgs))
	}
	if msgs[0].Role != string(schema.Tool) || msgs[0].ToolCallID != "call_weather" {
		t.Fatalf("page message = %+v, want tool call history", msgs[0])
	}

	last, _, err := session.GetMessagesPaginated(2, 3)
	if err != nil {
		t.Fatalf("GetMessagesPaginated() last page error = %v", err)
	}
	if len(last) != 1 || last[0].Role != string(schema.Assistant) {
		t.Fatalf("last page = %+v, want assistant message only", last)
	}
}

func TestPrepareIncludesToolCallHistoryForAgentMemory(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.ToolCall{})

	store, err := NewStore(db, nil, 20)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	user := createTestUser(t, db)
	session, err := store.GetOrCreate(user.ID, nil)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if err := session.AppendToolCall(schema.ToolCall{
		ID:   "call_weather",
		Type: "function",
		Function: schema.FunctionCall{
			Name:      "get-weather",
			Arguments: `{"city":"beijing"}`,
		},
	}); err != nil {
		t.Fatalf("append tool call: %v", err)
	}

	if err := session.AppendTool(&LocalMessage{
		Role:          string(schema.Tool),
		Content:       `{"temp":"31"}`,
		ToolCallID:    "call_weather",
		ToolName:      "get-weather",
		ToolArguments: `{"city":"beijing"}`,
	}); err != nil {
		t.Fatalf("append tool result: %v", err)
	}

	memory, err := NewConversationMemory(db, nil, 20)
	if err != nil {
		t.Fatalf("NewConversationMemory() error = %v", err)
	}

	conversationID := session.ID.String()
	ctx := WithSession(
		WithChatRequestMeta(context.Background(), ChatRequestMeta{
			UserID:         user.ID,
			ConversationID: &conversationID,
		}),
		session,
	)

	combined, _, err := memory.Prepare(ctx, []*schema.Message{
		schema.UserMessage("next question"),
	})
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}

	if len(combined) < 3 {
		t.Fatalf("Prepare() len = %d, want at least 3", len(combined))
	}

	foundToolCall := false
	foundToolResult := false
	for _, msg := range combined {
		if msg == nil {
			continue
		}
		if msg.Role == schema.Assistant && len(msg.ToolCalls) > 0 && msg.ToolCalls[0].Function.Name == "get-weather" {
			foundToolCall = true
		}
		if msg.Role == schema.Tool && msg.ToolCallID == "call_weather" && msg.ToolName == "get-weather" {
			foundToolResult = true
		}
	}

	if !foundToolCall {
		t.Fatal("Prepare() did not include assistant tool call history")
	}
	if !foundToolResult {
		t.Fatal("Prepare() did not include tool result history")
	}
}

func TestHistoryMessageToSchemaMessagesSkipsBrokenToolCallWithoutArguments(t *testing.T) {
	msgs := historyMessageToSchemaMessages(&LocalMessage{
		Role:          string(schema.Tool),
		Content:       `{"temp":"20"}`,
		ToolCallID:    "call_weather",
		ToolName:      "get-weather",
		ToolArguments: "",
	})

	if len(msgs) != 0 {
		t.Fatalf("len(msgs) = %d, want 0 because invalid tool history should be skipped entirely", len(msgs))
	}
}
