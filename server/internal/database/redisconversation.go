package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
)

/*
	对于conversation :
	第一次产生消息：先写 PostgreSQL，再顺手把消息追加进 Redis。
	短时间之后再次聊天：先查 Redis,如果命中并且消息条数不超过规定值，直接用缓存，不查数据库，
	没命中就去查全量历史，如果历史条数超过 cacheMaxEntries（规定值），不会回填 Redis

	失效判定：Redis key 会带 TTL(默认20min，可以设置)；如果一直没人访问，到期后这段缓存会自动失效。

	失效后再次查Redis，由于失效接着查pgsql，
	如果查出来的消息数 < 规定最大值 则 调用 HydrateMessages 重新灌回 Redis。
	如果 > cacheMaxEntries ，不会载入Redis

	即要么一直加入Redis，要么不加入Redis，无论失效不失效，检测到 < 20 都加入Redis
	当 > 20 又失效了，需要从sql 中读取 的时候 才不会放入Redis
*/
// 缓存中的单条会话消息结构。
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

// 会话历史缓存的命中状态。
type ConversationHistoryCacheStatus string

const (
	ConversationHistoryCacheMiss     ConversationHistoryCacheStatus = "miss"
	ConversationHistoryCacheHit      ConversationHistoryCacheStatus = "hit"
	ConversationHistoryCacheOverflow ConversationHistoryCacheStatus = "overflow"
)

// 会话历史缓存的统一接口定义。
type ConversationHistoryCache interface {
	AppendMessage(ctx context.Context, message CachedConversationMessage) error
	GetMessages(ctx context.Context, conversationID string, maxEntries int) ([]CachedConversationMessage, ConversationHistoryCacheStatus, error)
	HydrateMessages(ctx context.Context, conversationID string, messages []CachedConversationMessage) error
}

// 基于 Redis 的会话历史缓存实现。
type RedisConversationHistoryCache struct {
	client *redis.Client
	ttl    time.Duration
}

// redisClient 封装了连接池管理、发送命令、处理超时等所有与 Redis 交互的复杂逻辑。
// 创建一个 Redis 会话历史缓存实例。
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

// 追加一条消息到指定会话的缓存列表中。
func (c *RedisConversationHistoryCache) AppendMessage(ctx context.Context, message CachedConversationMessage) error {
	if c == nil || c.client == nil {
		return nil
	}
	if strings.TrimSpace(message.ConversationID) == "" || strings.TrimSpace(message.Role) == "" {
		return nil
	}

	//message 序列化 为json
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal cached conversation message: %w", err)
	}

	// 生成Redis 中的会话的key
	key := c.conversationKey(message.ConversationID)

	// 在 Go 的内存里创建一个管道对象 用来暂存即将执行的 Redis 命令。
	pipe := c.client.TxPipeline()
	// 把 RPUSH 命令和参数放进刚才创建的 pipe 的队列中，等待发送。
	pipe.RPush(ctx, key, payload) //把 payload 追加到 key 对应的 Redis 列表末尾，使用ctx作执行命令的控制对象，常见对控制超时/取消时候的管控
	// 把 EXPIRE 命令也追加到同一个队列中
	pipe.Expire(ctx, key, c.ttl) // 设置 过期时间
	// 产生网络IO/和磁盘内存交互地方 发送给Redis后Redis解析
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("append cached conversation message: %w", err)
	}
	return nil
}

// 读取指定会话的全部缓存消息并返回缓存状态。
func (c *RedisConversationHistoryCache) GetMessages(ctx context.Context, conversationID string, maxEntries int) ([]CachedConversationMessage, ConversationHistoryCacheStatus, error) {
	if c == nil || c.client == nil {
		return nil, ConversationHistoryCacheMiss, nil
	}

	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return nil, ConversationHistoryCacheMiss, nil
	}
	// 根据 conversationID 生成 key
	key := c.conversationKey(conversationID)

	size, err := c.client.LLen(ctx, key).Result()
	if err != nil {
		return nil, ConversationHistoryCacheMiss, fmt.Errorf("count cached conversation messages: %w", err)
	}
	if size == 0 { // -> 未命中
		return nil, ConversationHistoryCacheMiss, nil
	}
	if maxEntries > 0 && size > int64(maxEntries) { // 太多
		return nil, ConversationHistoryCacheOverflow, nil
	}

	// 取出整个列表
	values, err := c.client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, ConversationHistoryCacheMiss, fmt.Errorf("read cached conversation messages: %w", err)
	}

	messages := make([]CachedConversationMessage, 0, len(values))
	for _, value := range values {
		var message CachedConversationMessage
		// 反序列化 json -> Go 结构体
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

// 用一批消息重建指定会话的缓存内容。
// 一般用于当数据库里已经有完整历史，需要重新放进缓存的时候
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

// 生成会话历史缓存对应的 Redis 键名。
func (c *RedisConversationHistoryCache) conversationKey(conversationID string) string {
	return "agent:conversation-history:" + conversationID
}
