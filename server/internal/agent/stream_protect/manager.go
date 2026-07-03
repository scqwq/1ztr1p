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
	// Offset is the zero-based chunk index within the protected stream session.
	Offset int
	Chunk  agent.ChatChunk
	// Done means the stream completed normally after all chunks were delivered.
	Done bool
	// Err means the stream ended abnormally. Done and Err are mutually exclusive.
	Err error
}

type Subscription struct {
	StreamID       string
	ConversationID *string
	Events         <-chan Event
	closeOnce      sync.Once
	closeFn        func()
}

// Close detaches the current subscriber from a running protected stream.
// It is safe to call repeatedly and should run when the HTTP client disconnects.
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

// Manager keeps protected streaming sessions in memory.
// Each session caches emitted chunks so reconnecting clients can replay missing
// content without forcing the upstream model call to restart.
type Manager struct {
	now         func() time.Time
	newID       func() string
	ttl         time.Duration
	maxSessions int

	mu       sync.Mutex
	sessions map[string]*session
	order    []string
	subSeq   int64
}

type session struct {
	id             string
	userID         uint
	conversationID *string
	status         Status
	// chunks is the replay buffer used for resumable streaming.
	chunks      []agent.ChatChunk
	err         error
	completedAt *time.Time
	// subscribers exists only while the stream is still running.
	// Each subscriber receives replayed chunks first, then the live tail.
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

// Start creates a protected stream session and immediately attaches the first subscriber.
// The producer continues server-side even if that first subscriber disconnects.
func (m *Manager) Start(ctx context.Context, input StartInput, producer func(context.Context) agent.ChatStream, cleanup func()) (*Subscription, error) {
	if producer == nil {
		return nil, errors.New("producer is nil")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.pruneExpiredLocked()
	streamID := m.newID()
	sess := &session{
		id:             streamID,
		userID:         input.UserID,
		conversationID: cloneStringPtr(input.ConversationID),
		status:         StatusRunning,
		subscribers:    make(map[int64]chan Event),
	}
	sub := m.newSubscriptionLocked(sess, 0)

	m.sessions[streamID] = sess
	m.order = append(m.order, streamID)
	m.evictOverflowLocked()

	go m.run(ctx, streamID, producer, cleanup)
	return sub, nil
}

// Resume reconnects a client to an existing protected stream session.
// It replays cached chunks from offset and then attaches the caller to the live
// tail when upstream generation is still running.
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

// run is the only consumer of the upstream model stream.
// It converts the raw stream into cached events and broadcasts them to subscribers.
func (m *Manager) run(ctx context.Context, streamID string, producer func(context.Context) agent.ChatStream, cleanup func()) {
	if cleanup != nil {
		defer cleanup()
	}
	stream := producer(ctx)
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
			m.appendChunk(streamID, chunk)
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

	m.finish(streamID, nil)
}

// appendChunk writes a new chunk to the replay buffer and broadcasts it to
// all currently attached subscribers.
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
	for _, sub := range sess.subscribers {
		sub <- event
	}
}

// finish seals a session and sends a terminal event to all subscribers.
// Completed sessions stay cached for a short TTL so later reconnects can still replay.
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
		sub <- event
		close(sub)
	}

	time.AfterFunc(m.ttl, func() {
		m.expire(streamID, now)
	})
}

// expire removes a completed session after its retention window has passed.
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

// newSubscriptionLocked creates a subscription view while the manager lock is held.
// It queues cached chunks first, then attaches to the live tail or emits the
// terminal event immediately when the session has already ended.
func (m *Manager) newSubscriptionLocked(sess *session, offset int) *Subscription {
	events := make(chan Event, len(sess.chunks)-offset+8)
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

// pruneExpiredLocked opportunistically removes completed sessions whose TTL expired.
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

// evictOverflowLocked caps memory use when too many sessions are retained.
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

// unsubscribe removes one online subscriber and closes its channel.
// This prevents disconnected clients from leaving stale channels that slow or block broadcasts.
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
