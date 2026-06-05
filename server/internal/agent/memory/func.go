package memory

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func NewStore(db *gorm.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("db is nil")
	}
	return &Store{db: db}, nil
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
func NewConversationMemory(db *gorm.DB) (*ConversationMemory, error) {
	store, err := NewStore(db)
	if err != nil {
		return nil, err
	}
	return &ConversationMemory{store: store}, nil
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
			historyMessages = append(historyMessages, localMessageToSchema(msg))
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
		historyMessages = append(historyMessages, localMessageToSchema(msg))
	}

	systemMessages, otherMessages := splitSystemMessages(current)
	combined := make([]*schema.Message, 0, len(systemMessages)+len(historyMessages)+len(otherMessages))
	combined = append(combined, systemMessages...)
	combined = append(combined, historyMessages...)
	combined = append(combined, otherMessages...)
	return combined, session, nil
}

// 保存消息
func (m *ConversationMemory) SaveCompletion(session *Session, current []*schema.Message, reply string) error {
	if m == nil || session == nil {
		return nil
	}

	for _, msg := range current {
		if msg == nil || msg.Role != schema.User {
			continue
		}
		if err := session.Append(schemaMessageToLocal(msg)); err != nil {
			return err
		}
	}

	reply = strings.TrimSpace(reply)
	if reply == "" {
		return nil
	}

	return session.Append(&LocalMessage{
		Role:    string(schema.Assistant),
		Content: reply,
	})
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

	record := &model.Message{
		ConversationID: sess.ID,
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

	return sess.store.db.Model(&model.Conversation{}).
		Where("conversation_id = ?", sess.ID).
		Update("updated_at", msg.CreatedAt).Error
}

// 获取消息
func (sess *Session) GetMessages() ([]*LocalMessage, error) {
	var rows []model.Message
	if err := sess.store.db.
		Where("conversation_id = ?", sess.ID).
		Order("created_at ASC, message_id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	msgs := make([]*LocalMessage, 0, len(rows))
	for _, row := range rows {
		msgs = append(msgs, &LocalMessage{
			ID:             row.MessageID.String(),
			ConversationID: row.ConversationID.String(),
			Role:           row.Role,
			Content:        row.Content,
			CreatedAt:      row.CreatedAt,
			TokenUsage:     row.TokenUsage,
		})
	}
	return msgs, nil
}

func (sess *Session) Title() string {
	return sess.title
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
	return &schema.Message{
		Role:    schema.RoleType(msg.Role),
		Content: msg.Content,
	}
}

func schemaMessageToLocal(msg *schema.Message) *LocalMessage {
	if msg == nil {
		return nil
	}
	return &LocalMessage{
		Role:    string(msg.Role),
		Content: schemaMessageContent(msg),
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
