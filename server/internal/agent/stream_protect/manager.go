package stream_protect

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
)

type Status string

const (
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

const (
	defaultTTL         = 10 * time.Minute
	defaultMaxSessions = 512
)

var (
	ErrStreamNotFound      = errors.New("stream not found")
	ErrStreamAccessDenied  = errors.New("stream access denied")
	ErrInvalidStreamOffset = errors.New("invalid stream offset")
)

type Event struct {
	// Offset 表示该保护流会话内的 chunk 序号，从 0 开始。
	Offset int
	Chunk  agent.ChatChunk
	// Done 表示流已经正常结束，且所有 chunk 都已发送完成。
	Done bool
	// Err 表示流异常结束。实际使用中 Done 和 Err 二者只会出现其一。
	Err error
}

type Subscription struct {
	StreamID       string
	ConversationID *string
	Events         <-chan Event
	closeOnce      sync.Once
	closeFn        func()
}

// Close 用于将当前订阅者从正在运行的保护流中解绑。
// 它可以被安全地重复调用，并且应当在 HTTP 客户端提前断开时调用。
func (s *Subscription) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		if s.closeFn != nil {
			s.closeFn()
		}
	})
}

type StartInput struct {
	UserID         uint
	ConversationID *string
}

// Manager 在内存中维护一组受保护的流式会话。
// 每个会话都会缓存已经产出的 chunk，方便客户端重连后回放缺失内容，
// 避免上游模型调用被迫从头开始。
type Manager struct {
	now         func() time.Time
	newID       func() string
	ttl         time.Duration
	maxSessions int

	mu       sync.Mutex
	sessions map[string]*session //对话
	order    []string
	subSeq   int64
}

type session struct {
	id             string
	userID         uint
	conversationID *string
	status         Status
	// 断点重连用的回放缓冲区 生成过的内容放这里
	chunks      []agent.ChatChunk
	err         error
	completedAt *time.Time
	cancel      context.CancelFunc
	// subscribers 只在流仍然运行时存在。
	// 每个订阅者会先回放历史 chunk，再接收后续实时产出的 tail。
	subscribers map[int64]chan Event
}

func NewManager() *Manager {
	return &Manager{
		now:         time.Now,
		newID:       newStreamID,
		ttl:         defaultTTL,
		maxSessions: defaultMaxSessions,
		sessions:    make(map[string]*session),
	}
}

// Start 创建一个新的保护流会话，并立即挂上第一个订阅者。
// 即便这个首个订阅者稍后断开，底层 producer 也会继续在服务端运行。
func (m *Manager) Start(ctx context.Context, input StartInput, producer func(context.Context) agent.ChatStream, cleanup func()) (*Subscription, error) {
	if producer == nil {
		return nil, errors.New("producer is nil")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	// 清理过期旧会话
	m.pruneExpiredLocked()
	// new 一个 id
	streamID := m.newID()
	ctx, cancel := context.WithCancel(ctx)
	sess := &session{
		id:             streamID,
		userID:         input.UserID,
		conversationID: cloneStringPtr(input.ConversationID),
		status:         StatusRunning,
		cancel:         cancel,
		subscribers:    make(map[int64]chan Event),
	}
	sub := m.newSubscriptionLocked(sess, 0) // 给当前请求创建一个订阅 sub

	m.sessions[streamID] = sess // 放进 m.sessions
	m.order = append(m.order, streamID)
	m.evictOverflowLocked()

	go func() {
		defer cancel()
		m.run(ctx, streamID, producer, cleanup)
	}()
	return sub, nil
}

func (m *Manager) Stop(streamID string, userID uint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.sessions[streamID]
	if !ok {
		return ErrStreamNotFound
	}
	if sess.userID != userID {
		return ErrStreamAccessDenied
	}
	if sess.status == StatusRunning {
		sess.cancel()
	}
	return nil
}

// Resume 用于让客户端重新接入一个已存在的保护流会话。
// 它会先从 offset 开始回放已缓存的 chunk；
// 如果上游生成尚未结束，再把调用方挂到后续实时流上。
func (m *Manager) Resume(streamID string, userID uint, offset int) (*Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.pruneExpiredLocked()

	sess, ok := m.sessions[streamID]
	if !ok {
		return nil, ErrStreamNotFound
	}
	if sess.userID != userID {
		return nil, ErrStreamAccessDenied
	}
	if offset < 0 || offset > len(sess.chunks) {
		return nil, ErrInvalidStreamOffset
	}
	return m.newSubscriptionLocked(sess, offset), nil
}

// run 是上游模型流的唯一消费者。
// 它负责把原始流转换为“可缓存事件 + 对当前订阅者的广播”。
func (m *Manager) run(ctx context.Context, streamID string, producer func(context.Context) agent.ChatStream, cleanup func()) {
	if cleanup != nil {
		defer cleanup()
	}
	stream := producer(ctx) // 返回原始 agent.ChatStream
	chunks := stream.Chunks
	errs := stream.Errors

	for chunks != nil || errs != nil {
		select {
		case <-ctx.Done():
			m.finish(streamID, ctx.Err())
			return
		case chunk, ok := <-chunks:
			if !ok {
				chunks = nil
				continue
			}
			m.appendChunk(streamID, chunk) //每读一个 chunk，就append
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				m.finish(streamID, err)
				return
			}
		}
	}

	m.finish(streamID, ctx.Err())
}

// appendChunk 会把一个新的 chunk 写入回放缓冲区，
// 并同步广播给当前所有在线订阅者。 一边缓存，一边广播
func (m *Manager) appendChunk(streamID string, chunk agent.ChatChunk) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, ok := m.sessions[streamID]
	if !ok || sess.status != StatusRunning {
		return
	}
	offset := len(sess.chunks)
	sess.chunks = append(sess.chunks, chunk)
	event := Event{Offset: offset, Chunk: chunk}
	for id, sub := range sess.subscribers {
		select {
		case sub <- event:
		default:
			// A slow HTTP subscriber can reconnect and replay from the buffer.
			delete(sess.subscribers, id)
			close(sub)
		}
	}
}

// finish 用于封存一个会话，并向所有订阅者发送一次终止事件。
// 会话结束后不会立刻删除，而是会在一个短 TTL 内保留缓存结果，
// 这样稍后重连的客户端仍然可以完成回放。
func (m *Manager) finish(streamID string, err error) {
	m.mu.Lock()
	sess, ok := m.sessions[streamID]
	if !ok || sess.status != StatusRunning {
		m.mu.Unlock()
		return
	}

	now := m.now()
	subs := make([]chan Event, 0, len(sess.subscribers))
	for id, sub := range sess.subscribers {
		delete(sess.subscribers, id)
		subs = append(subs, sub)
	}
	if err != nil {
		sess.status = StatusFailed
		sess.err = err
	} else {
		sess.status = StatusSucceeded
		sess.err = nil
	}
	sess.completedAt = &now
	m.mu.Unlock()

	event := Event{Done: err == nil, Err: err}
	for _, sub := range subs {
		select {
		case sub <- event:
		default:
		}
		close(sub)
	}

	time.AfterFunc(m.ttl, func() {
		m.expire(streamID, now)
	})
}

// expire 会在保留窗口过期后移除一个已结束的会话。
func (m *Manager) expire(streamID string, completedAt time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, ok := m.sessions[streamID]
	if !ok || sess.completedAt == nil || !sess.completedAt.Equal(completedAt) {
		return
	}
	delete(m.sessions, streamID)
	m.removeFromOrderLocked(streamID)
}

// newSubscriptionLocked 在持锁状态下创建一个订阅视图。
// 它会先把已缓存的 chunk 写入订阅通道；
// 如果会话仍在运行，则继续挂接实时 tail；
// 如果会话已经结束，则立刻补发终止事件。
func (m *Manager) newSubscriptionLocked(sess *session, offset int) *Subscription {
	events := make(chan Event, len(sess.chunks)-offset+64)
	sub := &Subscription{
		StreamID:       sess.id,
		ConversationID: cloneStringPtr(sess.conversationID),
		Events:         events,
	}

	for i := offset; i < len(sess.chunks); i++ {
		events <- Event{Offset: i, Chunk: sess.chunks[i]}
	}

	if sess.status == StatusRunning {
		id := atomic.AddInt64(&m.subSeq, 1)
		sess.subscribers[id] = events
		sub.closeFn = func() {
			m.unsubscribe(sess.id, id, events)
		}
		return sub
	}

	events <- Event{Done: sess.err == nil, Err: sess.err}
	close(events)
	return sub
}

// pruneExpiredLocked 会在合适时机顺手清理 TTL 已过的完成态会话。
func (m *Manager) pruneExpiredLocked() {
	now := m.now()
	for _, streamID := range append([]string(nil), m.order...) {
		sess, ok := m.sessions[streamID]
		if !ok || sess.completedAt == nil {
			continue
		}
		if now.Sub(*sess.completedAt) < m.ttl {
			continue
		}
		delete(m.sessions, streamID)
		m.removeFromOrderLocked(streamID)
	}
}

// evictOverflowLocked 用于在会话数量过多时限制内存占用。
func (m *Manager) evictOverflowLocked() {
	for len(m.order) > m.maxSessions {
		oldest := m.order[0]
		m.order = m.order[1:]
		delete(m.sessions, oldest)
	}
}

func (m *Manager) removeFromOrderLocked(streamID string) {
	for i, id := range m.order {
		if id != streamID {
			continue
		}
		m.order = append(m.order[:i], m.order[i+1:]...)
		return
	}
}

// unsubscribe 会移除一个在线订阅者并关闭其通道。
// 这样可以避免已经断开的客户端残留一个陈旧通道，最终拖慢甚至阻塞广播。
func (m *Manager) unsubscribe(streamID string, subscriptionID int64, events chan Event) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, ok := m.sessions[streamID]
	if !ok {
		return
	}
	sub, ok := sess.subscribers[subscriptionID]
	if !ok || sub != events {
		return
	}
	delete(sess.subscribers, subscriptionID)
	close(events)
}

func cloneStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func newStreamID() string {
	return "stream-" + time.Now().UTC().Format("20060102150405.000000000")
}
