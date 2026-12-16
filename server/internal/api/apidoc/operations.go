package apidoc

import "github.com/aimmetal-tech/1ztrip/server/internal/model"

// Health documents the health check endpoint.
// @Summary Health check
// @Description Returns a simple service health marker.
// @Tags system
// @Produce json
// @Success 200 {object} apidoc.HealthResponse
// @Router /health [get]
func Health() {}

// ErrCodeCatalog documents the custom error code catalog endpoint.
// @Summary Error code catalog
// @Description Returns the current custom errcode catalog used by JSON APIs.
// @Tags system
// @Produce json
// @Success 200 {object} apidoc.ErrCodeCatalogResponse
// @Router /errcode [get]
func ErrCodeCatalog() {}

// Register documents user registration.
// @Summary Register user
// @Description Creates a user account when public registration is enabled.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.RegistrationRequest true "Registration credentials and password confirmation"
// @Param X-1zTrip-Client header string false "Web client identifier"
// @Param X-1zTrip-Session header string false "Use cookie for a same-origin Web session"
// @Success 201 {object} apidoc.AuthResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /auth/register [post]
func Register() {}

// RegisterWithInvite documents invite-based registration.
// @Summary Register with an invitation code
// @Description Creates the account and consumes the invitation together. Requires a password confirmation.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.InviteRegistrationRequest true "Registration credentials and invite code"
// @Param X-1zTrip-Client header string false "Web client identifier"
// @Param X-1zTrip-Session header string false "Use cookie for a same-origin Web session"
// @Success 201 {object} apidoc.AuthResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /auth/register/invite [post]
func RegisterWithInvite() {}

// RegistrationSettings documents the public registration switch.
// @Summary Read the public registration switch
// @Tags auth
// @Produce json
// @Success 200 {object} apidoc.RegistrationSettingsResponse
// @Router /auth/registration [get]
func RegistrationSettings() {}

// Login documents user login.
// @Summary Login user
// @Description Authenticates a user and returns a JWT token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.AuthRequest true "Login credentials"
// @Param X-1zTrip-Client header string false "Web client identifier"
// @Param X-1zTrip-Session header string false "Use cookie for a same-origin Web session"
// @Success 200 {object} apidoc.AuthResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /auth/login [post]
func Login() {}

// Refresh documents token refresh.
// @Summary Refresh token
// @Description Refreshes the bearer token from the Authorization header.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apidoc.AuthResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /auth/refresh [post]
func Refresh() {}

// Logout documents logout.
// @Summary Logout user
// @Description Completes the logout flow and clears the cookie for a same-origin Web session.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param X-1zTrip-Session header string false "Use cookie to clear the Web session"
// @Success 200 {object} apidoc.LogoutResponse
// @Router /auth/logout [post]
func Logout() {}

// WebSession documents the current authenticated Web user.
// @Summary Restore a Web session
// @Tags auth
// @Produce json
// @Success 200 {object} apidoc.WebSessionResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /auth/session [get]
func WebSession() {}

// WebChatOptions documents the available Web chat selections.
// @Summary List configured models and Jev availability
// @Tags agent
// @Produce json
// @Success 200 {object} apidoc.WebChatOptionsResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/options [get]
func WebChatOptions() {}

// StopWebChat documents cancellation of a protected stream owned by the user.
// @Summary Stop a chat stream
// @Tags agent
// @Accept json
// @Produce json
// @Param request body apidoc.StopWebChatRequest true "Stream identifier"
// @Success 200 {object} apidoc.StopWebChatResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/stop [post]
func StopWebChat() {}

// SearchMapCities documents city search for map exploration.
// @Summary Search map cities
// @Description Searches cities through the AMAP Web API via AMAP-client and returns WGS84 coordinates in the custom response envelope.
// @Tags map
// @Produce json
// @Security BearerAuth
// @Param q query string true "City keyword"
// @Param X-1zTrip-Map-Key header string false "Optional user-provided AMAP key"
// @Success 200 {object} apidoc.MapCitySearchResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Router /app/map/cities/search [get]
func SearchMapCities() {}

// SearchMapPois documents text POI search for map exploration.
// @Param X-1zTrip-Map-Key header string false "Optional user-provided AMAP key"
// @Summary Search map POIs
// @Description Searches POIs by keyword through the AMAP Web API via AMAP-client and returns WGS84 coordinates in the custom response envelope.
// @Tags map
// @Produce json
// @Security BearerAuth
// @Param q query string true "POI keyword"
// @Param city_id query string false "City identifier from city search"
// @Param city_name query string false "City name used by providers that require a city"
// @Success 200 {object} apidoc.MapPoiSearchResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Router /app/map/pois/search [get]
func SearchMapPois() {}

// SearchNearbyMapPois documents nearby POI search for map exploration.
// @Summary Search nearby map POIs
// @Description Searches nearby POIs around a WGS84 coordinate through the AMAP Web API via AMAP-client and returns WGS84 coordinates. Third-party provider failures return errcode 60000 with HTTP 502.
// @Tags map
// @Produce json
// @Security BearerAuth
// @Param lat query number true "WGS84 latitude"
// @Param lng query number true "WGS84 longitude"
// @Param radius query int false "Search radius in meters" default(1500) maximum(50000)
// @Param category query string false "POI category or keyword"
// @Success 200 {object} apidoc.MapPoiSearchResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Router /app/map/pois/nearby [get]
// @Param X-1zTrip-Map-Key header string false "Optional user-provided AMAP key"
func SearchNearbyMapPois() {}

// GetMapPoiDetail documents POI detail lookup for map exploration.
// @Summary Get map POI detail
// @Description Returns cached detail for one provider-prefixed poi_id, for example amap:B019B13TYL. Details are populated from prior AMAP-client search or nearby results.
// @Tags map
// @Produce json
// @Security BearerAuth
// @Param poi_id path string true "Provider-prefixed POI identifier"
// @Success 200 {object} apidoc.MapPoiDetailResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Router /app/map/pois/{poi_id} [get]
func GetMapPoiDetail() {}

// ChatCompletion documents the OpenAI-compatible chat endpoint.
// @Summary Create chat completion
// @Description Creates an OpenAI-compatible chat completion. When request.stream is true, the response is sent as text/event-stream with OpenAI-compatible chunks and X-Stream-Id; clients may reconnect with stream_resume_id and stream_offset to replay cached chunks while the protected stream is retained. Stream errors are SSE JSON payloads containing errcode, errmsg, and data.
// @Tags chat
// @Accept json,multipart/form-data
// @Produce json,text/event-stream
// @Security BearerAuth
// @Param request body model.ChatRequest true "Chat completion request"
// @Header 200 {string} X-Stream-Id "Protected stream id for resumable streaming responses"
// @Header 200 {string} X-Conversation-Id "Conversation id for streaming responses"
// @Success 200 {object} model.ChatCompletionResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Failure 504 {object} apidoc.ErrorResponse
// @Router /v1/chat/completions [post]
func ChatCompletion() {}

// AgentChatCompletion documents the authenticated agent chat endpoint.
// @Summary Create agent chat completion
// @Description Creates an OpenAI-compatible chat completion under the agent route. When request.stream is true, the response is sent as text/event-stream with OpenAI-compatible chunks and X-Stream-Id; clients may reconnect with stream_resume_id and stream_offset to replay cached chunks while the protected stream is retained. Stream errors are SSE JSON payloads containing errcode, errmsg, and data.
// @Tags agent
// @Accept json,multipart/form-data
// @Produce json,text/event-stream
// @Security BearerAuth
// @Param request body model.ChatRequest true "Chat completion request"
// @Param X-1zTrip-Client header string false "Web client identifier"
// @Header 200 {string} X-Stream-Id "Protected stream id for resumable streaming responses"
// @Header 200 {string} X-Conversation-Id "Conversation id for streaming responses"
// @Success 200 {object} model.ChatCompletionResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Failure 504 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/completions [post]
func AgentChatCompletion() {}

// AgentJSONChatCompletion documents the authenticated agent chat endpoint with JSON-wrapped assistant content.
// @Summary Create agent chat completion with JSON content payload
// @Description Creates an OpenAI-compatible chat completion under the agent route, but wraps the assistant message content as a JSON string containing role and message fields. When request.stream is true, the response is sent as text/event-stream with OpenAI-compatible chunks whose content stream forms that JSON string.
// @Tags agent
// @Accept json,multipart/form-data
// @Produce json,text/event-stream
// @Security BearerAuth
// @Param request body model.ChatRequest true "Chat completion request"
// @Success 200 {object} model.ChatCompletionResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Failure 504 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/completions/json [post]
func AgentJSONChatCompletion() {}

// AgentAsyncChatCompletion documents async chat task creation under the agent route.
// @Summary Create async agent chat task
// @Description Starts an asynchronous chat completion task and returns its snapshot.
// @Tags async
// @Accept json,multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param request body model.ChatRequest true "Chat completion request"
// @Success 202 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/completions/async [post]
func AgentAsyncChatCompletion() {}

// AgentTripAsyncPlanning documents dedicated trip async planning.
// @Summary Create async trip planning task
// @Description Starts a travel planning task from structured trip fields. The server renders the Agent prompt with Go text/template and returns an async task snapshot.
// @Tags async
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.TripAsyncRequest true "Trip planning request"
// @Success 202 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /agent/trips/async [post]
func AgentTripAsyncPlanning() {}

// AgentTicketAsyncPlanning documents dedicated ticket async planning.
// @Summary Create async ticket planning task
// @Description Starts a train-ticket planning task from structured ticket fields. The server renders the Agent prompt with Go text/template and returns an async task snapshot.
// @Tags async
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.TicketAsyncRequest true "Ticket planning request"
// @Param X-1zTrip-Map-Key header string false "Optional AMAP key for transfer-station verification"
// @Success 202 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /agent/tickets/async [post]
func AgentTicketAsyncPlanning() {}

// AgentGenuiChatCompletion documents GenUI streaming chat.
// @Summary Create GenUI streaming chat completion
// @Description Streams raw LLM output with A2UI tool calls as text/event-stream. Stream errors are SSE JSON payloads containing errcode, errmsg, and data.
// @Tags agent
// @Accept json
// @Produce text/event-stream
// @Security BearerAuth
// @Param request body model.GenuiChatRequest true "GenUI chat request"
// @Success 200 {object} model.ChatCompletionChunk
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Failure 504 {object} apidoc.ErrorResponse
// @Router /agent/v1/chat/completions/genui [post]
func AgentGenuiChatCompletion() {}

// ListConversations documents conversation listing.
// @Summary List conversations
// @Description Returns paginated conversations for the authenticated user.
// @Tags conversations
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20) maximum(100)
// @Success 200 {object} apidoc.ConversationListResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /agent/conversations [get]
func ListConversations() {}

// FindConversationHistory documents conversation message history.
// @Summary Get conversation history
// @Description Returns paginated messages for one conversation.
// @Tags conversations
// @Produce json
// @Security BearerAuth
// @Param conversation_id path string true "Conversation UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20) maximum(100)
// @Success 200 {object} apidoc.ConversationHistoryResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /agent/conversations/{conversation_id} [get]
func FindConversationHistory() {}

// DeleteConversation documents conversation deletion.
// @Summary Delete conversation
// @Description Deletes one conversation owned by the authenticated user.
// @Tags conversations
// @Produce json
// @Security BearerAuth
// @Param conversation_id path string true "Conversation UUID"
// @Success 200 {object} apidoc.ConversationIDResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /agent/conversations/{conversation_id} [delete]
func DeleteConversation() {}

// RenameConversation documents conversation renaming.
// @Summary Rename conversation
// @Description Updates the title of one conversation owned by the authenticated user.
// @Tags conversations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param conversation_id path string true "Conversation UUID"
// @Param request body apidoc.RenameConversationRequest true "New title"
// @Success 200 {object} apidoc.RenameConversationResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /agent/conversations/{conversation_id} [patch]
func RenameConversation() {}

// AsyncChatCompletion documents async chat task creation.
// @Summary Create async chat task
// @Description Starts an asynchronous chat completion task and returns its snapshot.
// @Tags async
// @Accept json,multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param request body model.ChatRequest true "Chat completion request"
// @Success 202 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /async [post]
func AsyncChatCompletion() {}

// GetAsyncTaskByQuery documents async task lookup by query parameter.
// @Summary Get async task by query
// @Description Returns an asynchronous chat task snapshot by id query parameter.
// @Tags async
// @Produce json
// @Security BearerAuth
// @Param id query string true "Async task UUID"
// @Success 200 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Router /async [get]
func GetAsyncTaskByQuery() {}

// GetAsyncTaskByPath documents async task lookup by path parameter.
// @Summary Get async task by path
// @Description Returns an asynchronous chat task snapshot by async_id path parameter.
// @Tags async
// @Produce json
// @Security BearerAuth
// @Param async_id path string true "Async task UUID"
// @Success 200 {object} apidoc.AsyncSnapshotResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Router /async/{async_id} [get]
func GetAsyncTaskByPath() {}

var _ = model.ChatRequest{}

// AsyncTaskList documents the history shown on the Web planning page.
// @Summary List the signed-in user's planning tasks
// @Tags async
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} apidoc.AsyncTaskListResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /async/tasks [get]
func AsyncTaskList() {}

// AsyncTaskDelete documents removal of a saved planning task.
// @Summary Delete an owned planning task
// @Tags async
// @Produce json
// @Security BearerAuth
// @Param async_id path string true "Task UUID"
// @Success 200 {object} apidoc.AsyncTaskDeleteResponse
// @Failure 400,401,404 {object} apidoc.ErrorResponse
// @Router /async/{async_id} [delete]
func AsyncTaskDelete() {}
