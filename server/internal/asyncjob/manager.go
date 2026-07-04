package asyncjob

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

type TaskError struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
}

type StructuredResultError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Attempt int    `json:"attempt"`
}

type Snapshot struct {
	AsyncID            string                 `json:"async_id"`
	PlanType           string                 `json:"plan_type"`
	Status             Status                 `json:"status"`
	UserID             uint                   `json:"-"`
	ConversationID     *string                `json:"conversation_id,omitempty"`
	Title              string                 `json:"title,omitempty"`
	Prompt             string                 `json:"prompt,omitempty"`
	Chunks             []agent.ChatChunk      `json:"chunks"`
	Result             string                 `json:"result"`
	Graph              AsyncGraph             `json:"graph"`
	Presentation       *AsyncPlanPresentation `json:"presentation,omitempty"`
	TicketChoices      *TicketChoices         `json:"ticket_choices,omitempty"`
	TicketChoicesError *StructuredResultError `json:"ticket_choices_error,omitempty"`
	TripChoices        *TripChoices           `json:"trip_choices,omitempty"`
	TripChoicesError   *StructuredResultError `json:"trip_choices_error,omitempty"`
	TripRoute          *TripRoute             `json:"trip_route,omitempty"`
	TripRouteError     *StructuredResultError `json:"trip_route_error,omitempty"`
	Error              *TaskError             `json:"error,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	StartedAt          *time.Time             `json:"started_at,omitempty"`
	UpdatedAt          time.Time              `json:"updated_at"`
	CompletedAt        *time.Time             `json:"completed_at,omitempty"`
}

type Manager struct {
	chatService   agent.ChatService
	logger        *slog.Logger
	now           func() time.Time
	newID         func() string
	timeout       time.Duration
	maxTasks      int
	semaphore     chan struct{}
	store         Store
	mu            sync.RWMutex
	tasks         map[string]*task
	insertionList []string
}

type task struct {
	Snapshot
	conversationIDInput *string
	messages            []*schema.Message
	options             submitOptions
}

type submitOptions struct {
	planType                 string
	title                    string
	requestPayload           []byte
	repairTicketChoices      bool
	ticketChoicesMaxAttempts int
	repairTripChoices        bool
	tripChoicesMaxAttempts   int
	repairTripRoute          bool
	tripRouteMaxAttempts     int
}

type Option func(*Manager)

func WithNow(now func() time.Time) Option {
	return func(m *Manager) {
		if now != nil {
			m.now = now
		}
	}
}

func WithIDGenerator(newID func() string) Option {
	return func(m *Manager) {
		if newID != nil {
			m.newID = newID
		}
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(m *Manager) {
		if timeout > 0 {
			m.timeout = timeout
		}
	}
}

func WithMaxConcurrent(maxConcurrent int) Option {
	return func(m *Manager) {
		if maxConcurrent > 0 {
			m.semaphore = make(chan struct{}, maxConcurrent)
		}
	}
}

func WithMaxTasks(maxTasks int) Option {
	return func(m *Manager) {
		if maxTasks > 0 {
			m.maxTasks = maxTasks
		}
	}
}

func WithStore(store Store) Option {
	return func(m *Manager) {
		m.store = store
	}
}

func NewManager(chatService agent.ChatService, logger *slog.Logger, opts ...Option) *Manager {
	m := &Manager{
		chatService: chatService,
		logger:      logger,
		now:         time.Now,
		newID:       uuid.NewString,
		timeout:     10 * time.Minute,
		maxTasks:    512,
		semaphore:   make(chan struct{}, 16),
		tasks:       make(map[string]*task),
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

func (m *Manager) Submit(userID uint, conversationID *string, messages []*schema.Message) Snapshot {
	return m.submit(userID, conversationID, messages, submitOptions{planType: defaultPlanType})
}

func (m *Manager) SubmitTicket(userID uint, conversationID *string, messages []*schema.Message) Snapshot {
	return m.SubmitTicketWithTitle(userID, conversationID, messages, "", nil)
}

func (m *Manager) SubmitTicketWithTitle(userID uint, conversationID *string, messages []*schema.Message, title string, requestPayload []byte) Snapshot {
	return m.submit(userID, conversationID, messages, submitOptions{
		planType:                 ticketPlanType,
		title:                    title,
		requestPayload:           requestPayload,
		repairTicketChoices:      true,
		ticketChoicesMaxAttempts: 2,
	})
}

func (m *Manager) SubmitTrip(userID uint, conversationID *string, messages []*schema.Message, title string, requestPayload []byte) Snapshot {
	return m.submit(userID, conversationID, messages, submitOptions{
		planType:             tripPlanType,
		title:                title,
		requestPayload:       requestPayload,
		repairTripRoute:      true,
		tripRouteMaxAttempts: 2,
	})
}

func (m *Manager) submit(userID uint, conversationID *string, messages []*schema.Message, opts submitOptions) Snapshot {
	id := m.newID()
	now := m.now()
	prompt := promptFromMessages(messages)
	title := strings.TrimSpace(opts.title)
	if title == "" {
		title = titleFromPrompt(prompt)
	}
	if opts.planType == "" {
		opts.planType = defaultPlanType
	}
	t := &task{
		Snapshot: Snapshot{
			AsyncID:   id,
			PlanType:  opts.planType,
			Status:    StatusPending,
			UserID:    userID,
			Title:     title,
			Prompt:    prompt,
			Chunks:    []agent.ChatChunk{},
			CreatedAt: now,
			UpdatedAt: now,
		},
		conversationIDInput: conversationID,
		messages:            messages,
		options:             opts,
	}

	m.mu.Lock()
	m.tasks[id] = t
	m.insertionList = append(m.insertionList, id)
	m.evictLocked()
	snapshot := cloneSnapshot(t.Snapshot)
	m.mu.Unlock()

	m.persistCreate(snapshot, conversationID, messages, opts.planType, opts.requestPayload)
	go m.run(id)
	return snapshot
}

func (m *Manager) Get(asyncID string) (Snapshot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, ok := m.tasks[asyncID]
	if !ok {
		return Snapshot{}, false
	}
	return cloneSnapshot(t.Snapshot), true
}

func (m *Manager) GetForUser(ctx context.Context, asyncID string, userID uint) (Snapshot, bool, error) {
	if snapshot, ok := m.Get(asyncID); ok {
		if snapshot.UserID != userID {
			return Snapshot{}, false, ErrTaskNotFound
		}
		return snapshot, true, nil
	}
	if m.store == nil {
		return Snapshot{}, false, nil
	}
	return m.store.Get(ctx, asyncID, userID)
}

func (m *Manager) ListForUser(ctx context.Context, userID uint, offset int, limit int) (ListResult, error) {
	if m.store == nil {
		return ListResult{Tasks: []Snapshot{}}, nil
	}
	return m.store.List(ctx, userID, offset, limit)
}

func (m *Manager) DeleteForUser(ctx context.Context, asyncID string, userID uint) (bool, error) {
	m.mu.Lock()
	if t, ok := m.tasks[asyncID]; ok && t.UserID == userID {
		delete(m.tasks, asyncID)
		for i, id := range m.insertionList {
			if id == asyncID {
				m.insertionList = append(m.insertionList[:i], m.insertionList[i+1:]...)
				break
			}
		}
	}
	m.mu.Unlock()
	if m.store == nil {
		return true, nil
	}
	return m.store.Delete(ctx, asyncID, userID)
}

func (m *Manager) MarkInterrupted(ctx context.Context) error {
	if m.store == nil {
		return nil
	}
	return m.store.MarkInterrupted(ctx, m.now())
}

func (m *Manager) run(asyncID string) {
	if !m.acquire() {
		m.fail(asyncID, constants.CodeTooManyRequests)
		return
	}
	defer m.release()

	ctx, cancel := context.WithTimeout(context.Background(), m.timeout)
	defer cancel()

	t, ok := m.markRunning(asyncID)
	if !ok {
		return
	}

	ctx = agentmemory.WithChatRequestMeta(ctx, agentmemory.ChatRequestMeta{
		UserID:         t.UserID,
		ConversationID: t.conversationIDInput,
	})

	_, session, err := m.chatService.Prepare(ctx, t.messages)
	if err != nil {
		m.failWithError(asyncID, err)
		return
	}
	if session != nil {
		convID := session.ID.String()
		ctx = agentmemory.WithSession(ctx, session)
		m.setConversationID(asyncID, &convID)
	}

	result, err := m.streamTask(ctx, asyncID, t.messages)
	if err != nil {
		m.failStreamError(asyncID, err)
		return
	}
	if t.options.repairTicketChoices {
		result, err = m.repairTicketChoices(ctx, asyncID, t.messages, result, t.options.ticketChoicesMaxAttempts)
		if err != nil {
			m.failWithStructuredError(asyncID, constants.CodeAgentResponseFailed, ticketChoicesFailureMessage, err)
			return
		}
	}
	if t.options.repairTripChoices {
		result, err = m.repairTripChoices(ctx, asyncID, t.messages, result, t.options.tripChoicesMaxAttempts)
		if err != nil {
			m.failWithStructuredError(asyncID, constants.CodeAgentResponseFailed, tripChoicesFailureMessage, err)
			return
		}
	}
	if t.options.repairTripRoute {
		result, err = m.repairTripRoute(ctx, asyncID, t.messages, result, t.options.tripRouteMaxAttempts)
		if err != nil {
			m.failWithStructuredError(asyncID, constants.CodeAgentResponseFailed, tripRouteFailureMessage, err)
			return
		}
	}

	m.succeed(asyncID, result)
}

func (m *Manager) streamTask(ctx context.Context, asyncID string, messages []*schema.Message) (string, error) {
	stream := m.chatService.Stream(ctx, messages)
	chunks := stream.Chunks
	errs := stream.Errors
	var result string

	for chunks != nil || errs != nil {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case chunk, ok := <-chunks:
			if !ok {
				chunks = nil
				continue
			}
			if chunk.Type == agent.ChunkTypeText {
				result += chunk.Content
			}
			m.appendChunk(asyncID, chunk, result)
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				return result, err
			}
		}
	}
	return result, nil
}

func (m *Manager) repairTicketChoices(ctx context.Context, asyncID string, baseMessages []*schema.Message, result string, maxAttempts int) (string, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if _, err := ParseTicketChoices(result); err == nil {
		m.clearTicketChoicesError(asyncID)
		return result, nil
	}

	var lastErr error
	current := result
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if _, err := ParseTicketChoices(current); err == nil {
			m.clearTicketChoicesError(asyncID)
			return current, nil
		} else {
			lastErr = err
			m.setTicketChoicesError(asyncID, attempt, err)
		}

		repairMessages := buildTicketChoicesRepairMessages(baseMessages, current, lastErr, attempt, maxAttempts)
		next, err := m.streamTask(ctx, asyncID, repairMessages)
		if err != nil {
			return current, err
		}
		current = next
	}
	if _, err := ParseTicketChoices(current); err == nil {
		m.clearTicketChoicesError(asyncID)
		return current, nil
	} else {
		lastErr = err
		m.setTicketChoicesError(asyncID, maxAttempts, err)
	}
	return current, fmt.Errorf("ticket_choices validation failed after %d repair attempts: %w", maxAttempts, lastErr)
}

func buildTicketChoicesRepairMessages(baseMessages []*schema.Message, previousResult string, validationErr error, attempt int, maxAttempts int) []*schema.Message {
	messages := append([]*schema.Message(nil), baseMessages...)
	messages = append(messages, &schema.Message{
		Role:    schema.Assistant,
		Content: previousResult,
	})
	messages = append(messages, &schema.Message{
		Role: schema.User,
		Content: BuildTicketChoicesRepairPrompt(TicketChoicesRepairInput{
			ValidationError: validationErr,
			PreviousResult:  previousResult,
			Attempt:         attempt,
			MaxAttempts:     maxAttempts,
		}),
	})
	return messages
}

func (m *Manager) repairTripChoices(ctx context.Context, asyncID string, baseMessages []*schema.Message, result string, maxAttempts int) (string, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if _, err := ParseTripChoices(result); err == nil {
		m.clearTripChoicesError(asyncID)
		return result, nil
	}

	var lastErr error
	current := result
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if _, err := ParseTripChoices(current); err == nil {
			m.clearTripChoicesError(asyncID)
			return current, nil
		} else {
			lastErr = err
			m.setTripChoicesError(asyncID, attempt, err)
		}

		repairMessages := buildTripChoicesRepairMessages(baseMessages, current, lastErr, attempt, maxAttempts)
		next, err := m.streamTask(ctx, asyncID, repairMessages)
		if err != nil {
			return current, err
		}
		current = next
	}
	if _, err := ParseTripChoices(current); err == nil {
		m.clearTripChoicesError(asyncID)
		return current, nil
	} else {
		lastErr = err
		m.setTripChoicesError(asyncID, maxAttempts, err)
	}
	return current, fmt.Errorf("trip_choices validation failed after %d repair attempts: %w", maxAttempts, lastErr)
}

func buildTripChoicesRepairMessages(baseMessages []*schema.Message, previousResult string, validationErr error, attempt int, maxAttempts int) []*schema.Message {
	messages := append([]*schema.Message(nil), baseMessages...)
	messages = append(messages, &schema.Message{
		Role:    schema.Assistant,
		Content: previousResult,
	})
	messages = append(messages, &schema.Message{
		Role: schema.User,
		Content: BuildTripChoicesRepairPrompt(TripChoicesRepairInput{
			ValidationError: validationErr,
			PreviousResult:  previousResult,
			Attempt:         attempt,
			MaxAttempts:     maxAttempts,
		}),
	})
	return messages
}

func (m *Manager) repairTripRoute(ctx context.Context, asyncID string, baseMessages []*schema.Message, result string, maxAttempts int) (string, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if _, err := ParseTripRoute(result); err == nil {
		m.clearTripRouteError(asyncID)
		return result, nil
	}

	var lastErr error
	current := result
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if _, err := ParseTripRoute(current); err == nil {
			m.clearTripRouteError(asyncID)
			return current, nil
		} else {
			lastErr = err
			m.setTripRouteError(asyncID, attempt, err)
		}

		repairMessages := buildTripRouteRepairMessages(baseMessages, current, lastErr, attempt, maxAttempts)
		next, err := m.streamTask(ctx, asyncID, repairMessages)
		if err != nil {
			return current, err
		}
		current = next
	}
	if _, err := ParseTripRoute(current); err == nil {
		m.clearTripRouteError(asyncID)
		return current, nil
	} else {
		lastErr = err
		m.setTripRouteError(asyncID, maxAttempts, err)
	}
	return current, fmt.Errorf("trip_route validation failed after %d repair attempts: %w", maxAttempts, lastErr)
}

func buildTripRouteRepairMessages(baseMessages []*schema.Message, previousResult string, validationErr error, attempt int, maxAttempts int) []*schema.Message {
	messages := append([]*schema.Message(nil), baseMessages...)
	messages = append(messages, &schema.Message{
		Role:    schema.Assistant,
		Content: previousResult,
	})
	messages = append(messages, &schema.Message{
		Role: schema.User,
		Content: BuildTripRouteRepairPrompt(TripRouteRepairInput{
			ValidationError: validationErr,
			PreviousResult:  previousResult,
			Attempt:         attempt,
			MaxAttempts:     maxAttempts,
		}),
	})
	return messages
}

func (m *Manager) acquire() bool {
	if m.semaphore == nil {
		return true
	}
	select {
	case m.semaphore <- struct{}{}:
		return true
	default:
		return false
	}
}

func (m *Manager) release() {
	if m.semaphore == nil {
		return
	}
	select {
	case <-m.semaphore:
	default:
	}
}

func (m *Manager) markRunning(asyncID string) (*task, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.tasks[asyncID]
	if !ok {
		return nil, false
	}
	now := m.now()
	t.Status = StatusRunning
	t.StartedAt = &now
	t.UpdatedAt = now
	m.persistRunning(asyncID, now)
	return t, true
}

func (m *Manager) setConversationID(asyncID string, conversationID *string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.ConversationID = conversationID
		t.UpdatedAt = now
		m.persistConversationID(asyncID, conversationID, now)
	}
}

func (m *Manager) appendChunk(asyncID string, chunk agent.ChatChunk, result string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.Chunks = append(t.Chunks, chunk)
		t.Result = result
		t.UpdatedAt = now
		m.persistProgress(asyncID, t.Chunks, result, now)
	}
}

func (m *Manager) succeed(asyncID string, result string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.Status = StatusSucceeded
		t.Result = result
		t.UpdatedAt = now
		t.CompletedAt = &now
		m.persistSucceeded(asyncID, result, now)
	}
}

func (m *Manager) fail(asyncID string, code constants.ErrCode) {
	m.failWithCode(asyncID, code, constants.ErrCodeMessage(code))
}

func (m *Manager) failWithError(asyncID string, err error) {
	code := errCodeForError(err)
	if m.logger != nil {
		m.logger.ErrorContext(context.Background(), "async_agent_task_failed",
			slog.String("async_id", asyncID),
			slog.Int("errcode", int(code)),
			slog.Any("error", err),
		)
	}
	m.failWithCode(asyncID, code, constants.ErrCodeMessage(code))
}

func (m *Manager) failStreamError(asyncID string, err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		m.fail(asyncID, constants.CodeLLMServiceTimeout)
		return
	}
	if errors.Is(err, context.Canceled) {
		m.fail(asyncID, constants.CodeRequestFailed)
		return
	}
	m.failWithError(asyncID, err)
}

func (m *Manager) failWithStructuredError(asyncID string, code constants.ErrCode, message string, err error) {
	if m.logger != nil {
		m.logger.WarnContext(context.Background(), "async_structured_result_validation_failed",
			slog.String("async_id", asyncID),
			slog.Int("errcode", int(code)),
			slog.String("message", message),
			slog.Any("error", err),
		)
	}
	m.failWithCode(asyncID, code, message)
}

func (m *Manager) failWithCode(asyncID string, code constants.ErrCode, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.Status = StatusFailed
		t.Error = &TaskError{ErrCode: code, ErrMsg: message}
		t.UpdatedAt = now
		t.CompletedAt = &now
		m.persistFailed(asyncID, *t.Error, now)
	}
}

func (m *Manager) setTicketChoicesError(asyncID string, attempt int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.TicketChoicesError = &StructuredResultError{
			Type:    "ticket_choices",
			Message: err.Error(),
			Attempt: attempt,
		}
		t.UpdatedAt = now
	}
}

func (m *Manager) clearTicketChoicesError(asyncID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		if t.TicketChoicesError == nil {
			return
		}
		now := m.now()
		t.TicketChoicesError = nil
		t.UpdatedAt = now
	}
}

func (m *Manager) setTripChoicesError(asyncID string, attempt int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.TripChoicesError = &StructuredResultError{
			Type:    "trip_choices",
			Message: err.Error(),
			Attempt: attempt,
		}
		t.UpdatedAt = now
	}
}

func (m *Manager) clearTripChoicesError(asyncID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		if t.TripChoicesError == nil {
			return
		}
		now := m.now()
		t.TripChoicesError = nil
		t.UpdatedAt = now
	}
}

func (m *Manager) setTripRouteError(asyncID string, attempt int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		now := m.now()
		t.TripRouteError = &StructuredResultError{
			Type:    "trip_route",
			Message: err.Error(),
			Attempt: attempt,
		}
		t.UpdatedAt = now
	}
}

func (m *Manager) clearTripRouteError(asyncID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if t, ok := m.tasks[asyncID]; ok {
		if t.TripRouteError == nil {
			return
		}
		now := m.now()
		t.TripRouteError = nil
		t.UpdatedAt = now
	}
}

func (m *Manager) evictLocked() {
	for len(m.insertionList) > m.maxTasks {
		oldest := m.insertionList[0]
		m.insertionList = m.insertionList[1:]
		delete(m.tasks, oldest)
	}
}

func (m *Manager) persistCreate(snapshot Snapshot, conversationID *string, messages []*schema.Message, planType string, requestPayload []byte) {
	if m.store == nil {
		return
	}
	if len(requestPayload) == 0 {
		requestPayload = requestPayloadFromMessages(conversationID, messages)
	}
	if err := m.store.Create(context.Background(), snapshot, snapshot.Title, snapshot.Prompt, requestPayload, planType); err != nil {
		m.logPersistError("async_task_persist_create_failed", snapshot.AsyncID, err)
	}
}

func (m *Manager) persistRunning(asyncID string, startedAt time.Time) {
	if m.store == nil {
		return
	}
	if err := m.store.UpdateRunning(context.Background(), asyncID, startedAt); err != nil {
		m.logPersistError("async_task_persist_running_failed", asyncID, err)
	}
}

func (m *Manager) persistConversationID(asyncID string, conversationID *string, updatedAt time.Time) {
	if m.store == nil {
		return
	}
	if err := m.store.UpdateConversationID(context.Background(), asyncID, conversationID, updatedAt); err != nil {
		m.logPersistError("async_task_persist_conversation_failed", asyncID, err)
	}
}

func (m *Manager) persistProgress(asyncID string, chunks []agent.ChatChunk, result string, updatedAt time.Time) {
	if m.store == nil {
		return
	}
	if err := m.store.UpdateProgress(context.Background(), asyncID, chunks, result, updatedAt); err != nil {
		m.logPersistError("async_task_persist_progress_failed", asyncID, err)
	}
}

func (m *Manager) persistSucceeded(asyncID string, result string, completedAt time.Time) {
	if m.store == nil {
		return
	}
	if err := m.store.UpdateSucceeded(context.Background(), asyncID, result, completedAt); err != nil {
		m.logPersistError("async_task_persist_success_failed", asyncID, err)
	}
}

func (m *Manager) persistFailed(asyncID string, taskError TaskError, completedAt time.Time) {
	if m.store == nil {
		return
	}
	if err := m.store.UpdateFailed(context.Background(), asyncID, taskError, completedAt); err != nil {
		m.logPersistError("async_task_persist_failure_failed", asyncID, err)
	}
}

func (m *Manager) logPersistError(message string, asyncID string, err error) {
	if m.logger == nil {
		return
	}
	m.logger.ErrorContext(context.Background(), message,
		slog.String("async_id", asyncID),
		slog.Any("error", err),
	)
}

func cloneSnapshot(snapshot Snapshot) Snapshot {
	snapshot.Chunks = append([]agent.ChatChunk(nil), snapshot.Chunks...)
	snapshot.Presentation = BuildAsyncPresentation(snapshot.Result)
	snapshot.TicketChoices = BuildTicketChoices(snapshot.Result)
	snapshot.TripChoices = BuildTripChoices(snapshot.Result)
	snapshot.TripRoute = BuildTripRoute(snapshot.Result)
	snapshot.Result = StripTripRouteBlocks(StripTripChoicesBlocks(StripTicketChoicesBlocks(StripPlanPresentationBlocks(snapshot.Result))))
	snapshot.Graph = BuildAsyncGraph(snapshot)
	return snapshot
}

func errCodeForError(err error) constants.ErrCode {
	switch {
	case errors.Is(err, agentmemory.ErrConversationNotFound):
		return constants.CodeConversationNotFound
	case errors.Is(err, agentmemory.ErrConversationAccessDenied):
		return constants.CodeConversationAccessDenied
	case errors.Is(err, context.DeadlineExceeded):
		return constants.CodeLLMServiceTimeout
	default:
		return constants.CodeLLMServiceError
	}
}
