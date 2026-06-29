package memory

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func NewStore(db *gorm.DB, historyCache database.ConversationHistoryCache, cacheMaxEntries int) (*Store, error) {
	if db == nil {
		return nil, errors.New("db is nil")
	}
	if cacheMaxEntries <= 0 {
		cacheMaxEntries = 20
	}
	return &Store{db: db, historyCache: historyCache, cacheMaxEntries: cacheMaxEntries}, nil
}

// 会话信息存到ctx，供后续agent层使用
func WithChatRequestMeta(ctx context.Context, meta ChatRequestMeta) context.Context {
	return context.WithValue(ctx, chatRequestContextKey{}, meta)
}

// 从ctx提取原数据，包括用户和对话uuid
func ChatRequestMetaFromContext(ctx context.Context) (ChatRequestMeta, bool) {
	meta, ok := ctx.Value(chatRequestContextKey{}).(ChatRequestMeta)
	return meta, ok
}

// WithSession 将已创建的 session 存入 ctx，避免重复调用 prepareMessages
func WithSession(ctx context.Context, session *Session) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, session)
}

// SessionFromContext 从 ctx 中提取已有的 session
func SessionFromContext(ctx context.Context) (*Session, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(*Session)
	return session, ok
}

// 创建新的会话实例
func NewConversationMemory(db *gorm.DB, historyCache database.ConversationHistoryCache, cacheMaxEntries int) (*ConversationMemory, error) {
	store, err := NewStore(db, historyCache, cacheMaxEntries)
	if err != nil {
		return nil, err
	}
	return &ConversationMemory{store: store}, nil
}

// Store exposes the underlying Store for direct operations.
func (m *ConversationMemory) Store() *Store {
	return m.store
}

// 让login返回uuid数组的 TODO
func (s *Store) ListConversationIDs(userID uint) ([]string, error) {
	var conversations []model.Conversation
	if err := s.db.
		Select("conversation_id").
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}

	uuids := make([]string, 0, len(conversations))
	for _, conversation := range conversations {
		uuids = append(uuids, conversation.ConversationID.String())
	}
	return uuids, nil
}

func (s *Store) GetOrCreate(userID uint, conversationID *string) (*Session, error) {
	if userID == 0 {
		return nil, errors.New("user id empty")
	}

	// conversationID 为 nil 或空字符串时，创建新会话
	if conversationID == nil || strings.TrimSpace(*conversationID) == "" {
		conversation := model.Conversation{UserID: userID, Title: ""}
		if err := s.db.Create(&conversation).Error; err != nil {
			return nil, err
		}
		return s.newSession(conversation), nil
	}

	parsed, err := uuid.Parse(*conversationID)
	if err != nil {
		return nil, err
	}

	var conversation model.Conversation
	if err := s.db.Where("conversation_id = ?", parsed).First(&conversation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			conversation = model.Conversation{
				ConversationID: parsed,
				UserID:         userID,
				Title:          "",
			}
			if err := s.db.Create(&conversation).Error; err != nil {
				return nil, err
			}
			return s.newSession(conversation), nil
		}
		return nil, err
	}
	if conversation.UserID != userID {
		return nil, ErrConversationAccessDenied
	}
	return s.newSession(conversation), nil
}

// 处理input，让历史消息和当前消息结合
// prepare在handler层(chat.go)被预调用，在agent下的chat.go中流式输出结束后在用persistReply调用save存回
func (m *ConversationMemory) Prepare(ctx context.Context, current []*schema.Message) ([]*schema.Message, *Session, error) {
	if m == nil {
		return current, nil, nil
	}

	// 从ctx提取session (如果 ctx 中已有 session（handler 预调用 Prepare），直接复用)
	if existing, ok := SessionFromContext(ctx); ok && existing != nil {
		history, err := existing.GetMessages()
		if err != nil {
			return nil, nil, err
		}
		historyMessages := make([]*schema.Message, 0, len(history))
		for _, msg := range history {
			historyMessages = append(historyMessages, historyMessageToSchemaMessages(msg)...)
		}
		systemMessages, otherMessages := splitSystemMessages(current)
		combined := make([]*schema.Message, 0, len(systemMessages)+len(historyMessages)+len(otherMessages))
		combined = append(combined, systemMessages...)
		combined = append(combined, historyMessages...)
		combined = append(combined, otherMessages...)
		return combined, existing, nil
	}

	meta, ok := ChatRequestMetaFromContext(ctx)
	if !ok || meta.UserID == 0 {
		return current, nil, nil
	}

	session, err := m.store.GetOrCreate(meta.UserID, meta.ConversationID)
	if err != nil {
		return nil, nil, err
	}

	history, err := session.GetMessages()
	if err != nil {
		return nil, nil, err
	}

	historyMessages := make([]*schema.Message, 0, len(history))
	for _, msg := range history {
		historyMessages = append(historyMessages, historyMessageToSchemaMessages(msg)...)
	}

	systemMessages, otherMessages := splitSystemMessages(current)
	combined := make([]*schema.Message, 0, len(systemMessages)+len(historyMessages)+len(otherMessages))
	combined = append(combined, systemMessages...)
	combined = append(combined, historyMessages...)
	combined = append(combined, otherMessages...)
	return combined, session, nil
}

// 保存消息
func (m *ConversationMemory) SaveCompletion(session *Session, current []*schema.Message, generated []*schema.Message, reply string) error {
	if m == nil || session == nil {
		return nil
	}

	for _, msg := range current {
		if msg == nil {
			continue
		}

		if msg.Role != schema.User {
			continue
		}
		if err := session.Append(schemaMessageToLocal(msg)); err != nil {
			return err
		}
	}

	for _, msg := range generated {
		if msg == nil {
			continue
		}

		switch msg.Role {
		case schema.Assistant:
			for _, toolCall := range msg.ToolCalls {
				if err := session.AppendToolCall(toolCall); err != nil {
					return err
				}
			}
		case schema.Tool:
			if err := session.AppendTool(schemaMessageToLocal(msg)); err != nil {
				return err
			}
		}
	}

	reply = strings.TrimSpace(reply)
	if reply == "" {
		return nil
	}

	if err := session.Append(&LocalMessage{
		Role:    string(schema.Assistant),
		Content: reply,
	}); err != nil {
		return err
	}

	if session.title == "" {
		title := generateTitle(current, reply)
		if title != "" {
			_ = session.SetTitle(title)
		}
	}

	return nil
}

func generateTitle(messages []*schema.Message, reply string) string {
	for _, msg := range messages {
		if msg == nil || msg.Role != schema.User {
			continue
		}
		content := schemaMessageContent(msg)
		content = strings.TrimSpace(content)
		if content == "" {
			continue
		}
		runes := []rune(content)
		if len(runes) > 50 {
			return string(runes[:50]) + "..."
		}
		return content
	}
	return ""
}

func (sess *Session) nextSeq() (int64, error) {
	var messageSeq int64
	if err := sess.store.db.
		Model(&model.Message{}).
		Where("conversation_id = ?", sess.ID).
		Select("COALESCE(MAX(seq), 0)").
		Scan(&messageSeq).Error; err != nil {
		return 0, err
	}
	var toolSeq int64
	if err := sess.store.db.
		Model(&model.ToolCall{}).
		Where("conversation_id = ?", sess.ID).
		Select("COALESCE(MAX(seq), 0)").
		Scan(&toolSeq).Error; err != nil {
		return 0, err
	}

	if toolSeq > messageSeq {
		messageSeq = toolSeq
	}
	return messageSeq + 1, nil
}

func (s *Store) newSession(conversation model.Conversation) *Session {
	return &Session{
		ID:        conversation.ConversationID,
		userID:    conversation.UserID,
		title:     conversation.Title,
		createdAt: conversation.CreatedAt,
		updatedAt: conversation.UpdatedAt,
		store:     s,
	}
}

// 将消息存到数据库
func (sess *Session) Append(msg *LocalMessage) error {
	if msg == nil {
		return errors.New("msg nil")
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	if msg.Seq == 0 {
		seq, err := sess.nextSeq()
		if err != nil {
			return err
		}
		msg.Seq = seq
	}

	record := &model.Message{
		ConversationID: sess.ID,
		Seq:            msg.Seq,
		Role:           msg.Role,
		Content:        msg.Content,
		CreatedAt:      msg.CreatedAt,
		TokenUsage:     msg.TokenUsage,
	}

	if err := sess.store.db.Create(record).Error; err != nil {
		return err
	}
	msg.ID = record.MessageID.String()
	msg.ConversationID = sess.ID.String()
	if err := sess.appendMessageToRedisCache(msg); err != nil {
		return err
	}

	return sess.store.db.Model(&model.Conversation{}).
		Where("conversation_id = ?", sess.ID).
		Update("updated_at", msg.CreatedAt).Error
}

func (sess *Session) AppendToolCall(toolCall schema.ToolCall) error {
	callID := strings.TrimSpace(toolCall.ID)
	name := strings.TrimSpace(toolCall.Function.Name)
	arguments := strings.TrimSpace(toolCall.Function.Arguments)

	if callID == "" && name == "" && arguments == "" {
		return nil
	}

	if callID != "" {
		var existing model.ToolCall
		result := sess.store.db.
			Where("conversation_id = ? AND call_id = ?", sess.ID, callID).
			Order("seq DESC, created_at DESC").
			Limit(1).
			Find(&existing)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 {
			updates := map[string]any{}
			if existing.Name == "" && name != "" {
				updates["name"] = name
			}
			if existing.Arguments == "" && arguments != "" {
				updates["arguments"] = arguments
			}
			if len(updates) > 0 {
				if err := sess.store.db.Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
			}
			return nil
		}
	}

	seq, err := sess.nextSeq()
	if err != nil {
		return err
	}

	record := &model.ToolCall{
		ConversationID: sess.ID,
		Seq:            seq,
		CallID:         callID,
		Name:           name,
		Arguments:      arguments,
		CallResult:     "",
		CreatedAt:      time.Now(),
	}
	if record.CallID == "" {
		record.CallID = uuid.NewString()
	}

	if err := sess.store.db.Create(record).Error; err != nil {
		return err
	}

	return sess.store.db.Model(&model.Conversation{}).
		Where("conversation_id = ?", sess.ID).
		Update("updated_at", record.CreatedAt).Error
}

func (sess *Session) AppendTool(msg *LocalMessage) error {
	if msg == nil {
		return errors.New("tool msg nil")
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	if msg.Seq == 0 {
		seq, err := sess.nextSeq()
		if err != nil {
			return err
		}
		msg.Seq = seq
	}

	callID := strings.TrimSpace(msg.ToolCallID)
	if callID == "" {
		callID = strings.TrimSpace(msg.ID)
	}
	if callID == "" {
		callID = uuid.NewString()
	}
	toolName := strings.TrimSpace(msg.ToolName)
	if toolName == "" {
		toolName = "tool"
	}

	var record model.ToolCall
	result := sess.store.db.
		Where("conversation_id = ? AND call_id = ?", sess.ID, callID).
		Order("seq DESC, created_at DESC").
		Limit(1).
		Find(&record)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		record = model.ToolCall{
			ConversationID: sess.ID,
			Seq:            msg.Seq,
			CallID:         callID,
			Name:           toolName,
			Arguments:      strings.TrimSpace(msg.ToolArguments),
			CallResult:     strings.TrimSpace(msg.Content),
			CreatedAt:      msg.CreatedAt,
		}
		if err := sess.store.db.Create(&record).Error; err != nil {
			return err
		}
	} else {
		record.Name = toolName
		if strings.TrimSpace(msg.ToolArguments) != "" {
			record.Arguments = strings.TrimSpace(msg.ToolArguments)
		}
		record.CallResult = strings.TrimSpace(msg.Content)
		if err := sess.store.db.Model(&record).Updates(map[string]any{
			"name":        record.Name,
			"arguments":   record.Arguments,
			"call_result": record.CallResult,
		}).Error; err != nil {
			return err
		}
	}

	msg.ID = record.ToolCallID.String()
	msg.ConversationID = sess.ID.String()
	msg.Seq = record.Seq
	msg.ToolCallID = record.CallID
	msg.ToolName = record.Name
	msg.ToolArguments = record.Arguments
	msg.Content = record.CallResult
	msg.CallResult = record.CallResult
	if err := sess.appendMessageToRedisCache(msg); err != nil {
		return err
	}

	return sess.store.db.Model(&model.Conversation{}).
		Where("conversation_id = ?", sess.ID).
		Update("updated_at", msg.CreatedAt).Error
}

// GetMessages returns all messages in the session ordered by time.
func (sess *Session) GetMessages() ([]*LocalMessage, error) {
	if sess.store.historyCache != nil {
		cached, status, err := sess.store.historyCache.GetMessages(context.Background(), sess.ID.String(), sess.store.cacheMaxEntries)
		if err == nil && status == database.ConversationHistoryCacheHit {
			return cachedConversationMessagesToLocal(cached), nil
		}
	}

	msgs, err := sess.loadMessagesIncludingToolCalls()
	if err != nil {
		return nil, err
	}

	if sess.store.historyCache != nil && len(msgs) > 0 && len(msgs) <= sess.store.cacheMaxEntries {
		if err := sess.store.historyCache.HydrateMessages(context.Background(), sess.ID.String(), localMessagesToCachedConversation(msgs)); err != nil {
			return nil, err
		}
	}

	return msgs, nil
}

// GetMessagesPaginated returns a page of messages and the total count.
func (sess *Session) GetMessagesPaginated(offset, limit int) ([]*LocalMessage, int64, error) {
	msgs, err := sess.loadMessagesIncludingToolCalls()
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(msgs))
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		return []*LocalMessage{}, total, nil
	}
	if offset >= len(msgs) {
		return []*LocalMessage{}, total, nil
	}

	end := offset + limit
	if end > len(msgs) {
		end = len(msgs)
	}
	return msgs[offset:end], total, nil
}

func (sess *Session) loadMessagesIncludingToolCalls() ([]*LocalMessage, error) {
	var messages []model.Message
	if err := sess.store.db.
		Where("conversation_id = ?", sess.ID).
		Order("seq ASC, message_id ASC").
		Find(&messages).Error; err != nil {
		return nil, err
	}

	var toolCalls []model.ToolCall
	if err := sess.store.db.
		Where("conversation_id = ?", sess.ID).
		Order("seq ASC, tool_call_id ASC").
		Find(&toolCalls).Error; err != nil {
		return nil, err
	}

	msgs := make([]*LocalMessage, 0, len(messages)+len(toolCalls))
	for _, row := range messages {
		msgs = append(msgs, messageRowToLocal(row))
	}

	for _, row := range toolCalls {
		msgs = append(msgs, toolCallRowToLocal(row))
	}

	sort.SliceStable(msgs, func(i, j int) bool {
		if msgs[i].Seq == msgs[j].Seq {
			return msgs[i].CreatedAt.Before(msgs[j].CreatedAt)
		}
		return msgs[i].Seq < msgs[j].Seq
	})

	return msgs, nil
}

func (sess *Session) Title() string {
	return sess.title
}

// SetTitle updates the conversation title.
func (sess *Session) SetTitle(title string) error {
	if err := sess.store.db.Model(&model.Conversation{}).
		Where("conversation_id = ?", sess.ID).
		Update("title", title).Error; err != nil {
		return err
	}
	sess.title = title
	return nil
}

// DeleteConversation deletes a conversation and its messages (cascade).
func (s *Store) DeleteConversation(conversationID uuid.UUID, userID uint) error {
	var conversation model.Conversation
	if err := s.db.Where("conversation_id = ?", conversationID).First(&conversation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrConversationNotFound
		}
		return err
	}
	if conversation.UserID != userID {
		return ErrConversationAccessDenied
	}

	if err := s.db.Where("conversation_id = ?", conversationID).Delete(&model.ToolCall{}).Error; err != nil {
		return err
	}
	if err := s.db.Where("conversation_id = ?", conversationID).Delete(&model.Message{}).Error; err != nil {
		return err
	}
	return s.db.Where("conversation_id = ?", conversationID).Delete(&model.Conversation{}).Error
}

// 把消息分为系统消息和非系统消息，便于实现memory
func splitSystemMessages(messages []*schema.Message) ([]*schema.Message, []*schema.Message) {
	systemMessages := make([]*schema.Message, 0, len(messages))
	otherMessages := make([]*schema.Message, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		if msg.Role == schema.System {
			systemMessages = append(systemMessages, msg)
			continue
		}
		otherMessages = append(otherMessages, msg)
	}
	return systemMessages, otherMessages
}

// 转换，可能有用
func localMessageToSchema(msg *LocalMessage) *schema.Message {
	out := &schema.Message{
		Role:    schema.RoleType(msg.Role),
		Content: msg.Content,
	}
	if out.Role == schema.Tool {
		out.ToolCallID = msg.ToolCallID
		out.ToolName = msg.ToolName
	}
	return out
}

func historyMessageToSchemaMessages(msg *LocalMessage) []*schema.Message {
	if msg == nil {
		return nil
	}
	if msg.Role != string(schema.Tool) {
		return []*schema.Message{localMessageToSchema(msg)}
	}

	toolCallID := strings.TrimSpace(msg.ToolCallID)
	toolName := strings.TrimSpace(msg.ToolName)
	toolArguments := strings.TrimSpace(msg.ToolArguments)
	if toolCallID == "" || toolName == "" || toolArguments == "" {
		return nil
	}

	toolMessage := localMessageToSchema(msg)
	toolMessage.Content = compactToolResultForMemory(msg.Content)
	return []*schema.Message{
		{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   toolCallID,
					Type: "function",
					Function: schema.FunctionCall{
						Name:      toolName,
						Arguments: toolArguments,
					},
				},
			},
		},
		toolMessage,
	}
}

func compactToolResultForMemory(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return content
	}

	const maxLen = 1200
	if len(content) <= maxLen {
		return content
	}

	return content[:maxLen] + "\n...[tool result truncated for memory]"
}

func schemaMessageToLocal(msg *schema.Message) *LocalMessage {
	if msg == nil {
		return nil
	}
	return &LocalMessage{
		ID:            msg.ToolCallID,
		Role:          string(msg.Role),
		Content:       schemaMessageContent(msg),
		ToolCallID:    msg.ToolCallID,
		ToolName:      msg.ToolName,
		ToolArguments: toolArgumentsFromSchema(msg),
	}
}

func schemaMessageContent(msg *schema.Message) string {
	if msg == nil {
		return ""
	}
	if strings.TrimSpace(msg.Content) != "" {
		return msg.Content
	}

	parts := make([]string, 0, len(msg.UserInputMultiContent))
	for _, part := range msg.UserInputMultiContent {
		switch part.Type {
		case schema.ChatMessagePartTypeText:
			if strings.TrimSpace(part.Text) != "" {
				parts = append(parts, part.Text)
			}
		case schema.ChatMessagePartTypeImageURL:
			if part.Image == nil {
				continue
			}
			if part.Image.URL != nil && strings.TrimSpace(*part.Image.URL) != "" {
				parts = append(parts, "[image] "+*part.Image.URL)
				continue
			}
			parts = append(parts, "[image]")
		}
	}
	return strings.Join(parts, "\n")
}

func toolArgumentsFromSchema(msg *schema.Message) string {
	if msg == nil || len(msg.ToolCalls) == 0 {
		return ""
	}
	parts := make([]string, 0, len(msg.ToolCalls))
	for _, toolCall := range msg.ToolCalls {
		if strings.TrimSpace(toolCall.Function.Arguments) == "" {
			continue
		}
		parts = append(parts, toolCall.Function.Arguments)
	}
	return strings.Join(parts, "\n")
}

func messageRowToLocal(row model.Message) *LocalMessage {
	return &LocalMessage{
		ID:             row.MessageID.String(),
		ConversationID: row.ConversationID.String(),
		Role:           row.Role,
		Content:        row.Content,
		Seq:            row.Seq,
		CreatedAt:      row.CreatedAt,
		TokenUsage:     row.TokenUsage,
	}
}

func toolCallRowToLocal(row model.ToolCall) *LocalMessage {
	return &LocalMessage{
		ID:             row.ToolCallID.String(),
		ConversationID: row.ConversationID.String(),
		Role:           string(schema.Tool),
		Content:        row.CallResult,
		Seq:            row.Seq,
		CreatedAt:      row.CreatedAt,
		ToolCallID:     row.CallID,
		ToolName:       row.Name,
		ToolArguments:  row.Arguments,
		CallResult:     row.CallResult,
	}
}

func (sess *Session) appendMessageToRedisCache(msg *LocalMessage) error {
	if sess == nil || msg == nil || sess.store.historyCache == nil {
		return nil
	}
	return sess.store.historyCache.AppendMessage(context.Background(), cachedConversationMessageFromLocal(msg))
}

func cachedConversationMessageFromLocal(msg *LocalMessage) database.CachedConversationMessage {
	return database.CachedConversationMessage{
		ID:             msg.ID,
		ConversationID: msg.ConversationID,
		Role:           msg.Role,
		Content:        msg.Content,
		Seq:            msg.Seq,
		CreatedAt:      msg.CreatedAt,
		TokenUsage:     msg.TokenUsage,
		ToolCallID:     msg.ToolCallID,
		ToolName:       msg.ToolName,
		ToolArguments:  msg.ToolArguments,
		CallResult:     msg.CallResult,
	}
}

func cachedConversationMessagesToLocal(messages []database.CachedConversationMessage) []*LocalMessage {
	locals := make([]*LocalMessage, 0, len(messages))
	for _, msg := range messages {
		locals = append(locals, &LocalMessage{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			Role:           msg.Role,
			Content:        msg.Content,
			Seq:            msg.Seq,
			CreatedAt:      msg.CreatedAt,
			TokenUsage:     msg.TokenUsage,
			ToolCallID:     msg.ToolCallID,
			ToolName:       msg.ToolName,
			ToolArguments:  msg.ToolArguments,
			CallResult:     msg.CallResult,
		})
	}
	return locals
}

func localMessagesToCachedConversation(messages []*LocalMessage) []database.CachedConversationMessage {
	cached := make([]database.CachedConversationMessage, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		cached = append(cached, cachedConversationMessageFromLocal(msg))
	}
	return cached
}
