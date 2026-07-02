package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// CachedToolCallResult stores the latest reusable tool output for one conversation and argument set.
type CachedToolCallResult struct {
	ConversationID string    `json:"conversation_id"`
	ToolCallID     string    `json:"tool_call_id,omitempty"`
	Seq            int64     `json:"seq,omitempty"`
	CallID         string    `json:"call_id,omitempty"`
	ToolName       string    `json:"tool_name"`
	ToolArguments  string    `json:"tool_arguments"`
	CallResult     string    `json:"call_result"`
	OK             bool      `json:"ok"`
	ErrorType      string    `json:"error_type,omitempty"`
	Retryable      bool      `json:"retryable,omitempty"`
	AttemptCount   int       `json:"attempt_count,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type ToolResultCache interface {
	Save(ctx context.Context, result CachedToolCallResult) error
	SaveWithTTL(ctx context.Context, result CachedToolCallResult, ttl time.Duration) error
	GetByConversationToolAndArguments(ctx context.Context, conversationID string, toolName string, toolArguments string) (*CachedToolCallResult, error)
}

type RedisToolResultCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisToolResultCache(client *redis.Client, ttl time.Duration) *RedisToolResultCache {
	if client == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = 20 * time.Minute
	}
	return &RedisToolResultCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *RedisToolResultCache) Save(ctx context.Context, result CachedToolCallResult) error {
	return c.SaveWithTTL(ctx, result, c.ttl)
}

func (c *RedisToolResultCache) SaveWithTTL(ctx context.Context, result CachedToolCallResult, ttl time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}

	result.ToolName = strings.TrimSpace(result.ToolName)
	result.ToolArguments = NormalizeToolArguments(result.ToolArguments)
	if strings.TrimSpace(result.ConversationID) == "" || result.ToolName == "" {
		return nil
	}
	if result.CreatedAt.IsZero() {
		result.CreatedAt = time.Now()
	}
	if ttl <= 0 {
		ttl = c.ttl
	}

	key := c.toolResultKey(result.ConversationID, result.ToolName, result.ToolArguments)
	return SetJSON(ctx, c.client, key, result, ttl)
}

func (c *RedisToolResultCache) GetByConversationToolAndArguments(ctx context.Context, conversationID string, toolName string, toolArguments string) (*CachedToolCallResult, error) {
	if c == nil || c.client == nil {
		return nil, nil
	}

	conversationID = strings.TrimSpace(conversationID)
	toolName = strings.TrimSpace(toolName)
	toolArguments = NormalizeToolArguments(toolArguments)
	if conversationID == "" || toolName == "" {
		return nil, nil
	}

	key := c.toolResultKey(conversationID, toolName, toolArguments)
	result, err := GetJSON[CachedToolCallResult](ctx, c.client, key)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	if c.ttl > 0 {
		_ = c.client.Expire(ctx, key, c.ttl).Err()
	}
	return result, nil
}

func NormalizeToolArguments(arguments string) string {
	arguments = strings.TrimSpace(arguments)
	if arguments == "" {
		return ""
	}

	var decoded any
	if err := json.Unmarshal([]byte(arguments), &decoded); err != nil {
		return arguments
	}

	normalized, err := json.Marshal(decoded)
	if err != nil {
		return arguments
	}
	return string(normalized)
}

func SetJSON(ctx context.Context, client *redis.Client, key string, value any, ttl time.Duration) error {
	if client == nil {
		return nil
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal redis json for key %s: %w", key, err)
	}
	if err := client.Set(ctx, key, payload, ttl).Err(); err != nil {
		return fmt.Errorf("set redis key %s: %w", key, err)
	}
	return nil
}

func GetJSON[T any](ctx context.Context, client *redis.Client, key string) (*T, error) {
	if client == nil {
		return nil, nil
	}

	payload, err := client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("get redis key %s: %w", key, err)
	}

	var value T
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		return nil, fmt.Errorf("unmarshal redis key %s: %w", key, err)
	}
	return &value, nil
}

func (c *RedisToolResultCache) toolResultKey(conversationID string, toolName string, toolArguments string) string {
	hash := sha256.Sum256([]byte(toolArguments))
	return fmt.Sprintf(
		"agent:tool-result:conversation:%s:tool:%s:args:%s",
		conversationID,
		toolName,
		hex.EncodeToString(hash[:]),
	)
}
