package apidoc

import (
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"gorm.io/datatypes"
)

type JourneyCitiesResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    []journey.City    `json:"data"`
}

type JourneyPageResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    journey.Page      `json:"data"`
}

type JourneySearchResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    journey.Result    `json:"data"`
}

type SavedJourneyResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    journey.Saved     `json:"data"`
}

type SavedJourneyListData struct {
	Journeys   []journey.Saved `json:"journeys"`
	Pagination PaginationMeta  `json:"pagination"`
}

type SavedJourneyListResponse struct {
	ErrCode constants.ErrCode    `json:"errcode"`
	ErrMsg  string               `json:"errmsg"`
	Data    SavedJourneyListData `json:"data"`
}

type ErrorResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"30003"`
	ErrMsg  string            `json:"errmsg" example:"invalid json body"`
	Data    any               `json:"data" swaggertype:"object"`
}

type ModelSettingsData struct {
	Model     string `json:"model"`
	BaseURL   string `json:"base_url"`
	HasAPIKey bool   `json:"has_api_key"`
	IsOwner   bool   `json:"is_owner,omitempty"`
}

type ModelSettingsResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    ModelSettingsData `json:"data"`
}

type AccountPageResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    auth.AccountPage  `json:"data"`
}

type EmptyResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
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

type RegistrationSettingsResponse struct {
	ErrCode constants.ErrCode          `json:"errcode"`
	ErrMsg  string                     `json:"errmsg"`
	Data    model.RegistrationSettings `json:"data"`
}

type IssuedInviteResponse struct {
	ErrCode constants.ErrCode  `json:"errcode"`
	ErrMsg  string             `json:"errmsg"`
	Data    model.IssuedInvite `json:"data"`
}

type WebSessionResponse struct {
	ErrCode constants.ErrCode  `json:"errcode" example:"0"`
	ErrMsg  string             `json:"errmsg"`
	Data    model.AuthUserInfo `json:"data"`
}

type WebChatOptionsData struct {
	Models []string `json:"models"`
	Jev    bool     `json:"jev"`
}

type WebChatOptionsResponse struct {
	ErrCode constants.ErrCode  `json:"errcode" example:"0"`
	ErrMsg  string             `json:"errmsg"`
	Data    WebChatOptionsData `json:"data"`
}

type StopWebChatRequest struct {
	StreamID string `json:"stream_id" binding:"required"`
}

type StopWebChatData struct {
	Stopped bool `json:"stopped"`
}

type StopWebChatResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg"`
	Data    StopWebChatData   `json:"data"`
}

type LogoutData struct {
	Message string `json:"message" example:"logged out"`
}

type LogoutResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    LogoutData        `json:"data"`
}

type MapSourceStatus struct {
	Enabled bool   `json:"enabled" example:"true"`
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"transport error: authorization required"`
}

type MapCity struct {
	CityID      string  `json:"city_id" example:"210200"`
	Name        string  `json:"name" example:"大连市"`
	DisplayName string  `json:"display_name" example:"辽宁省 · 大连市"`
	Province    string  `json:"province" example:"辽宁省"`
	District    string  `json:"district" example:"中山区"`
	Lat         float64 `json:"lat" example:"38.913962"`
	Lng         float64 `json:"lng" example:"121.614786"`
}

type MapPoi struct {
	PoiID          string        `json:"poi_id" example:"amap:B019B13TYL"`
	Source         string        `json:"source" example:"amap"`
	Name           string        `json:"name" example:"星海广场"`
	Address        string        `json:"address" example:"中山路572号"`
	CityName       string        `json:"city_name" example:"大连市"`
	Category       string        `json:"category" example:"风景名胜"`
	Lat            float64       `json:"lat" example:"38.880426"`
	Lng            float64       `json:"lng" example:"121.588739"`
	DistanceMeters int           `json:"distance_meters,omitempty" example:"850"`
	Score          int           `json:"score,omitempty" example:"108"`
	Province       string        `json:"province,omitempty" example:"辽宁省"`
	District       string        `json:"district,omitempty" example:"沙河口区"`
	Photos         []MapPoiPhoto `json:"photos,omitempty"`
}

type MapPoiPhoto struct {
	Title string `json:"title,omitempty" example:"星海广场"`
	URL   string `json:"url" example:"https://store.is.autonavi.com/showpic/example.jpg"`
}

type MapCitySearchData struct {
	Cities       []MapCity                  `json:"cities"`
	Partial      bool                       `json:"partial" example:"false"`
	SourceStatus map[string]MapSourceStatus `json:"source_status"`
}

type MapCitySearchResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    MapCitySearchData `json:"data"`
}

type MapPoiSearchData struct {
	Pois         []MapPoi                   `json:"pois"`
	Partial      bool                       `json:"partial" example:"false"`
	SourceStatus map[string]MapSourceStatus `json:"source_status"`
}

type MapPoiSearchResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    MapPoiSearchData  `json:"data"`
}

type MapPoiDetailResponse struct {
	ErrCode constants.ErrCode `json:"errcode" example:"0"`
	ErrMsg  string            `json:"errmsg" example:"success"`
	Data    MapPoi            `json:"data"`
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
	AsyncID            string                          `json:"async_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	PlanType           string                          `json:"plan_type" example:"async_plan"`
	Status             asyncjob.Status                 `json:"status" example:"running"`
	ConversationID     *string                         `json:"conversation_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	Title              string                          `json:"title,omitempty" example:"杭州两日游"`
	Prompt             string                          `json:"prompt,omitempty" example:"帮我规划杭州两日游"`
	Chunks             []agent.ChatChunk               `json:"chunks"`
	Result             string                          `json:"result" example:"Trip plan content"`
	Graph              asyncjob.AsyncGraph             `json:"graph"`
	PhaseSummaries     []asyncjob.PhaseSummary         `json:"phase_summaries"`
	CurrentSummary     string                          `json:"current_summary,omitempty" example:"已完成大连滨海路线摘要"`
	Presentation       *asyncjob.AsyncPlanPresentation `json:"presentation,omitempty"`
	TicketChoices      *asyncjob.TicketChoices         `json:"ticket_choices,omitempty"`
	TicketChoicesError *asyncjob.StructuredResultError `json:"ticket_choices_error,omitempty"`
	TripChoices        *asyncjob.TripChoices           `json:"trip_choices,omitempty"`
	TripChoicesError   *asyncjob.StructuredResultError `json:"trip_choices_error,omitempty"`
	TripRoute          *asyncjob.TripRoute             `json:"trip_route,omitempty"`
	TripRouteError     *asyncjob.StructuredResultError `json:"trip_route_error,omitempty"`
	Error              *asyncjob.TaskError             `json:"error,omitempty"`
	CreatedAt          time.Time                       `json:"created_at"`
	StartedAt          *time.Time                      `json:"started_at,omitempty"`
	UpdatedAt          time.Time                       `json:"updated_at"`
	CompletedAt        *time.Time                      `json:"completed_at,omitempty"`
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

type AsyncTaskListData struct {
	Tasks      []asyncjob.Snapshot `json:"tasks"`
	Pagination PaginationMeta      `json:"pagination"`
}
type AsyncTaskListResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    AsyncTaskListData `json:"data"`
}
type AsyncTaskDeleteData struct {
	AsyncID string `json:"async_id"`
}
type AsyncTaskDeleteResponse struct {
	ErrCode constants.ErrCode   `json:"errcode"`
	ErrMsg  string              `json:"errmsg"`
	Data    AsyncTaskDeleteData `json:"data"`
}
