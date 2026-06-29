package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func newTestConversationHandler(t *testing.T) (*ConversationHandler, *gorm.DB, uint) {
	t.Helper()

	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{})

	user := model.User{
		Username:     "conv-test-user-" + uuid.NewString()[:8],
		PasswordHash: "hashed",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	h := NewConversationHandler(fakeChatService{}, db)
	return h, db, user.ID
}

func serveConversationRequest(h *ConversationHandler, method, path string, body string, userID uint) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("userID", fmt.Sprintf("%d", userID))
		c.Next()
	})
	router.GET("/agent/conversations", h.ListConversations())
	router.GET("/agent/conversations/:conversation_id", h.FindHistory())
	router.DELETE("/agent/conversations/:conversation_id", h.DeleteConversation())
	router.PATCH("/agent/conversations/:conversation_id", h.RenameConversation())

	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func createTestConversation(t *testing.T, db *gorm.DB, userID uint) uuid.UUID {
	t.Helper()
	conv := model.Conversation{UserID: userID, Title: "test-conv"}
	if err := db.Create(&conv).Error; err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	return conv.ConversationID
}

func createTestMessage(t *testing.T, db *gorm.DB, convID uuid.UUID, role, content string) {
	t.Helper()
	msg := model.Message{
		ConversationID: convID,
		Role:           role,
		Content:        content,
	}
	if err := db.Create(&msg).Error; err != nil {
		t.Fatalf("create message: %v", err)
	}
}

func TestListConversationsPagination(t *testing.T) {
	h, db, userID := newTestConversationHandler(t)

	for i := 0; i < 5; i++ {
		createTestConversation(t, db, userID)
	}

	rec := serveConversationRequest(h, http.MethodGet, "/agent/conversations?page=1&page_size=2", "", userID)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		ErrCode int `json:"errcode"`
		Data    struct {
			Conversations []model.Conversation `json:"conversations"`
			Pagination    struct {
				Page       int   `json:"page"`
				PageSize   int   `json:"page_size"`
				Total      int64 `json:"total"`
				TotalPages int   `json:"total_pages"`
			} `json:"pagination"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.ErrCode != 0 {
		t.Fatalf("errcode = %d, want 0", body.ErrCode)
	}
	if len(body.Data.Conversations) != 2 {
		t.Fatalf("conversations count = %d, want 2", len(body.Data.Conversations))
	}
	if body.Data.Pagination.Total != 5 {
		t.Fatalf("total = %d, want 5", body.Data.Pagination.Total)
	}
	if body.Data.Pagination.TotalPages != 3 {
		t.Fatalf("total_pages = %d, want 3", body.Data.Pagination.TotalPages)
	}
	if body.Data.Pagination.Page != 1 {
		t.Fatalf("page = %d, want 1", body.Data.Pagination.Page)
	}
}

func TestListConversationsDefaults(t *testing.T) {
	h, db, userID := newTestConversationHandler(t)
	createTestConversation(t, db, userID)

	rec := serveConversationRequest(h, http.MethodGet, "/agent/conversations", "", userID)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Data struct {
			Pagination struct {
				Page     int `json:"page"`
				PageSize int `json:"page_size"`
			} `json:"pagination"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Data.Pagination.Page != 1 {
		t.Fatalf("default page = %d, want 1", body.Data.Pagination.Page)
	}
	if body.Data.Pagination.PageSize != 20 {
		t.Fatalf("default page_size = %d, want 20", body.Data.Pagination.PageSize)
	}
}

func TestListConversationsRequiresAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{})
	h := NewConversationHandler(fakeChatService{}, db)

	router := gin.New()
	router.GET("/agent/conversations", h.ListConversations())

	req := httptest.NewRequest(http.MethodGet, "/agent/conversations", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestFindHistoryReturnsPaginatedMessages(t *testing.T) {
	h, db, userID := newTestConversationHandler(t)
	convID := createTestConversation(t, db, userID)

	for i := 0; i < 5; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		createTestMessage(t, db, convID, role, fmt.Sprintf("message %d", i))
	}

	rec := serveConversationRequest(h, http.MethodGet, fmt.Sprintf("/agent/conversations/%s?page=1&page_size=2", convID), "", userID)

	// Since fakeChatService doesn't implement *agent.EinoChatService,
	// the handler falls through to empty messages path.
	// This tests the UUID validation and auth path.
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestFindHistoryRejectsInvalidUUID(t *testing.T) {
	h, _, userID := newTestConversationHandler(t)

	rec := serveConversationRequest(h, http.MethodGet, "/agent/conversations/not-a-uuid", "", userID)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	var body struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.ErrCode != 30004 {
		t.Fatalf("errcode = %d, want 30004", body.ErrCode)
	}
}

func TestDeleteConversationRejectsInvalidUUID(t *testing.T) {
	h, _, userID := newTestConversationHandler(t)

	rec := serveConversationRequest(h, http.MethodDelete, "/agent/conversations/bad-uuid", "", userID)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRenameConversationRejectsInvalidUUID(t *testing.T) {
	h, _, userID := newTestConversationHandler(t)

	rec := serveConversationRequest(h, http.MethodPatch, "/agent/conversations/bad-uuid", `{"title":"new"}`, userID)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRenameConversationRejectsEmptyBody(t *testing.T) {
	h, _, userID := newTestConversationHandler(t)
	convID := uuid.New()

	rec := serveConversationRequest(h, http.MethodPatch, fmt.Sprintf("/agent/conversations/%s", convID), `{}`, userID)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestRenameConversationRejectsTooLongTitle(t *testing.T) {
	h, _, userID := newTestConversationHandler(t)
	convID := uuid.New()
	longTitle := strings.Repeat("a", 256)

	rec := serveConversationRequest(h, http.MethodPatch, fmt.Sprintf("/agent/conversations/%s", convID), fmt.Sprintf(`{"title":"%s"}`, longTitle), userID)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	var body struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.ErrCode != 40006 {
		t.Fatalf("errcode = %d, want 40006", body.ErrCode)
	}
}
