package model

import "encoding/json"

type ChatRequest struct {
	Model          string        `json:"model"`
	Messages       []ChatMessage `json:"messages"`
	Stream         bool          `json:"stream"`
	ConversationID *string       `json:"conversation_id"` // NULL 表示创建新会话
	StreamResumeID *string       `json:"stream_resume_id,omitempty"`
	StreamOffset   int           `json:"stream_offset,omitempty"`
	WebModel       string        `json:"web_model,omitempty"`
	WebJev         *bool         `json:"web_jev,omitempty"`
}

type ChatMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type ContentPart struct {
	Type     string        `json:"type"`
	Text     string        `json:"text,omitempty"`
	ImageURL *ImageURLPart `json:"image_url,omitempty"`
}

type ImageURLPart struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// 返回的时候会返回ConversationID
type ChatCompletionResponse struct {
	ID             string                 `json:"id"`
	Object         string                 `json:"object"`
	Created        int64                  `json:"created"`
	Model          string                 `json:"model"`
	Choices        []ChatCompletionChoice `json:"choices"`
	Usage          ChatCompletionUsage    `json:"usage"`
	ConversationID *string                `json:"conversation_id,omitempty"`
}

type ChatCompletionChoice struct {
	Index        int                   `json:"index"`
	Message      ChatCompletionMessage `json:"message"`
	FinishReason string                `json:"finish_reason"`
}

type ChatCompletionMessage struct {
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	ToolCalls []ToolCallChunk `json:"tool_calls,omitempty"`
}

type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// 返回的时候会返回ConversationID
type ChatCompletionChunk struct {
	ID             string                      `json:"id"`
	Object         string                      `json:"object"`
	Created        int64                       `json:"created"`
	Model          string                      `json:"model"`
	Choices        []ChatCompletionChunkChoice `json:"choices"`
	ConversationID *string                     `json:"conversation_id,omitempty"`
}

type ChatCompletionChunkChoice struct {
	Index        int                      `json:"index"`
	Delta        ChatCompletionChunkDelta `json:"delta"`
	FinishReason *string                  `json:"finish_reason"`
}

type ChatCompletionChunkDelta struct {
	Role      string          `json:"role,omitempty"`
	Content   string          `json:"content,omitempty"`
	ToolCalls []ToolCallChunk `json:"tool_calls,omitempty"`
}

type ToolCallChunk struct {
	Index    int               `json:"index"`
	ID       string            `json:"id,omitempty"`
	Type     string            `json:"type,omitempty"`
	Function FunctionCallChunk `json:"function,omitempty"`
}

type FunctionCallChunk struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

type GenuiChatRequest struct {
	Model          string        `json:"model"`
	Messages       []ChatMessage `json:"messages"`
	Stream         bool          `json:"stream"`
	ConversationID *string       `json:"conversation_id"`
	SystemPrompt   string        `json:"system_prompt"`
	UseTools       bool          `json:"use_tools"`
}
