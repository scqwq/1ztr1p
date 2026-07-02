package apidoc

import (
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"gorm.io/datatypes"
)

type ErrorResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"30003"`
	ErrMsg  string            `json:"errmsg" example:"invalid json body"`
	Data    any               `json:"data" swaggertype:"object"`
}

type HealthData struct {
	Status string `json:"status" example:"ok"`
}

type HealthResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    HealthData        `json:"data"`
}

type ErrCodeCatalogResponse struct {
	ErrCode constants.ErrCode        `json:"errcode" example:"0"`
	ErrMsg  string                   `json:"errmsg" example:"success"`
	Data    constants.ErrCodeCatalog `json:"data"`
}

type AuthResponse struct {
	ErrCode constants.ErrCode  `json:"errcode" example:"0"`
	ErrMsg  string             `json:"errmsg" example:"success"`
	Data    model.AuthResponse `json:"data"`
}

type LogoutData struct {
	Message string `json:"message" example:"logged out"`
}

type LogoutResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    LogoutData        `json:"data"`
}

type ChatErrorSSE struct {
	ErrCode constants.ErrCode `json:"errcode" example:"60001"`
	ErrMsg  string            `json:"errmsg" example:"llm service error"`
	Data    any               `json:"data" swaggertype:"object"`
}

type AsyncSnapshotResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    AsyncSnapshot     `json:"data"`
}

type AsyncSnapshot struct {
	AsyncID        string                          `json:"async_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status         asyncjob.Status                 `json:"status" example:"running"`
	ConversationID *string                         `json:"conversation_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	Chunks         []agent.ChatChunk               `json:"chunks"`
	Result         string                          `json:"result" example:"Trip plan content"`
	Graph          asyncjob.AsyncGraph             `json:"graph"`
	Presentation   *asyncjob.AsyncPlanPresentation `json:"presentation,omitempty"`
	Error          *asyncjob.TaskError             `json:"error,omitempty"`
	CreatedAt      time.Time                       `json:"created_at"`
	StartedAt      *time.Time                      `json:"started_at,omitempty"`
	UpdatedAt      time.Time                       `json:"updated_at"`
	CompletedAt    *time.Time                      `json:"completed_at,omitempty"`
}

type PaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"page_size" example:"20"`
	Total      int64 `json:"total" example:"42"`
	TotalPages int   `json:"total_pages" example:"3"`
}

type Conversation struct {
	ConversationID string         `json:"conversation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	UserID         uint           `json:"user_id" example:"1"`
	Title          string         `json:"title" example:"Shanghai weekend trip"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Metadata       datatypes.JSON `json:"metadata" swaggertype:"object"`
}

type ConversationListData struct {
	Conversations []Conversation `json:"conversations"`
	Pagination    PaginationMeta `json:"pagination"`
}

type ConversationListResponse struct {
	ErrCode constants.ErrCode    `json:"errcode" example:"0"`
	ErrMsg  string               `json:"errmsg" example:"success"`
	Data    ConversationListData `json:"data"`
}

type Message struct {
	ConversationID string    `json:"conversation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	MessageID      string    `json:"message_id" example:"550e8400-e29b-41d4-a716-446655440002"`
	Seq            int64     `json:"seq" example:"1"`
	Role           string    `json:"role" example:"user"`
	Content        string    `json:"content" example:"Plan a trip to Hangzhou"`
	CreatedAt      time.Time `json:"created_at"`
	TokenUsage     *int      `json:"token_usage,omitempty" example:"128"`
}

type ConversationHistoryData struct {
	ConversationID string         `json:"conversation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Messages       []Message      `json:"messages"`
	Pagination     PaginationMeta `json:"pagination"`
}

type ConversationHistoryResponse struct {
	ErrCode constants.ErrCode       `json:"errcode" example:"0"`
	ErrMsg  string                  `json:"errmsg" example:"success"`
	Data    ConversationHistoryData `json:"data"`
}

type ConversationIDData struct {
	ConversationID string `json:"conversation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
}

type ConversationIDResponse struct {
	ErrCode constants.ErrCode  `json:"errcode" example:"0"`
	ErrMsg  string             `json:"errmsg" example:"success"`
	Data    ConversationIDData `json:"data"`
}

type RenameConversationRequest struct {
	Title string `json:"title" binding:"required" example:"Shanghai weekend trip"`
}

type RenameConversationData struct {
	ConversationID string `json:"conversation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Title          string `json:"title" example:"Shanghai weekend trip"`
}

type RenameConversationResponse struct {
	ErrCode constants.ErrCode      `json:"errcode" example:"0"`
	ErrMsg  string                 `json:"errmsg" example:"success"`
	Data    RenameConversationData `json:"data"`
}
