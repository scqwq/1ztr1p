package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type CachedConversationMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	Seq            int64     `json:"seq"`
	CreatedAt      time.Time `json:"created_at"`
	TokenUsage     *int      `json:"token_usage,omitempty"`
	ToolCallID     string    `json:"tool_call_id,omitempty"`
	ToolName       string    `json:"tool_name,omitempty"`
	ToolArguments  string    `json:"tool_arguments,omitempty"`
	CallResult     string    `json:"call_result,omitempty"`
}

type ConversationHistoryCacheStatus string

const (
	ConversationHistoryCacheMiss     ConversationHistoryCacheStatus = "miss"
	ConversationHistoryCacheHit      ConversationHistoryCacheStatus = "hit"
	ConversationHistoryCacheOverflow ConversationHistoryCacheStatus = "overflow"
)

type ConversationHistoryCache interface {
	AppendMessage(ctx context.Context, message CachedConversationMessage) error
	GetMessages(ctx context.Context, conversationID string, maxEntries int) ([]CachedConversationMessage, ConversationHistoryCacheStatus, error)
	HydrateMessages(ctx context.Context, conversationID string, messages []CachedConversationMessage) error
}

type RedisConversationHistoryCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisConversationHistoryCache(client *redis.Client, ttl time.Duration) *RedisConversationHistoryCache {
	if client == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = 20 * time.Minute
	}
	return &RedisConversationHistoryCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *RedisConversationHistoryCache) AppendMessage(ctx context.Context, message CachedConversationMessage) error {
	if c == nil || c.client == nil {
		return nil
	}
	if strings.TrimSpace(message.ConversationID) == "" || strings.TrimSpace(message.Role) == "" {
		return nil
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal cached conversation message: %w", err)
	}

	key := c.conversationKey(message.ConversationID)
	pipe := c.client.TxPipeline()
	pipe.RPush(ctx, key, payload)
	pipe.Expire(ctx, key, c.ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("append cached conversation message: %w", err)
	}
	return nil
}

func (c *RedisConversationHistoryCache) GetMessages(ctx context.Context, conversationID string, maxEntries int) ([]CachedConversationMessage, ConversationHistoryCacheStatus, error) {
	if c == nil || c.client == nil {
		return nil, ConversationHistoryCacheMiss, nil
	}

	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return nil, ConversationHistoryCacheMiss, nil
	}

	key := c.conversationKey(conversationID)
	size, err := c.client.LLen(ctx, key).Result()
	if err != nil {
		return nil, ConversationHistoryCacheMiss, fmt.Errorf("count cached conversation messages: %w", err)
	}
	if size == 0 {
		return nil, ConversationHistoryCacheMiss, nil
	}
	if maxEntries > 0 && size > int64(maxEntries) {
		return nil, ConversationHistoryCacheOverflow, nil
	}

	values, err := c.client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, ConversationHistoryCacheMiss, fmt.Errorf("read cached conversation messages: %w", err)
	}

	messages := make([]CachedConversationMessage, 0, len(values))
	for _, value := range values {
		var message CachedConversationMessage
		if err := json.Unmarshal([]byte(value), &message); err != nil {
			return nil, ConversationHistoryCacheMiss, fmt.Errorf("unmarshal cached conversation message: %w", err)
		}
		messages = append(messages, message)
	}

	if c.ttl > 0 {
		_ = c.client.Expire(ctx, key, c.ttl).Err()
	}
	return messages, ConversationHistoryCacheHit, nil
}

func (c *RedisConversationHistoryCache) HydrateMessages(ctx context.Context, conversationID string, messages []CachedConversationMessage) error {
	if c == nil || c.client == nil {
		return nil
	}

	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" || len(messages) == 0 {
		return nil
	}

	key := c.conversationKey(conversationID)
	pipe := c.client.TxPipeline()
	pipe.Del(ctx, key)

	values := make([]any, 0, len(messages))
	for _, message := range messages {
		payload, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("marshal hydrated cached conversation message: %w", err)
		}
		values = append(values, payload)
	}
	pipe.RPush(ctx, key, values...)
	pipe.Expire(ctx, key, c.ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("hydrate cached conversation messages: %w", err)
	}
	return nil
}

func (c *RedisConversationHistoryCache) conversationKey(conversationID string) string {
	return "agent:conversation-history:" + conversationID
}
