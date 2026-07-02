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
// @Description Creates a user account and returns a JWT token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.AuthRequest true "Registration credentials"
// @Success 201 {object} apidoc.AuthResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 500 {object} apidoc.ErrorResponse
// @Router /auth/register [post]
func Register() {}

// Login documents user login.
// @Summary Login user
// @Description Authenticates a user and returns a JWT token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.AuthRequest true "Login credentials"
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
// @Description Completes the client-side logout flow.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} apidoc.LogoutResponse
// @Router /auth/logout [post]
func Logout() {}

// ChatCompletion documents the OpenAI-compatible chat endpoint.
// @Summary Create chat completion
// @Description Creates an OpenAI-compatible chat completion. When request.stream is true, the response is sent as text/event-stream with OpenAI-compatible chunks; stream errors are SSE JSON payloads containing errcode, errmsg, and data.
// @Tags chat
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
// @Router /v1/chat/completions [post]
func ChatCompletion() {}

// AgentChatCompletion documents the authenticated agent chat endpoint.
// @Summary Create agent chat completion
// @Description Creates an OpenAI-compatible chat completion under the agent route. When request.stream is true, the response is sent as text/event-stream with OpenAI-compatible chunks; stream errors are SSE JSON payloads containing errcode, errmsg, and data.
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
