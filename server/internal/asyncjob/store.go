package asyncjob

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	defaultPlanType         = "async_plan"
	ticketPlanType          = "ticket_async_plan"
	tripPlanType            = "trip_async_plan"
	interruptedAfterRestart = "服务重启后任务已中断"
)

var ErrTaskNotFound = errors.New("async task not found")

type ListResult struct {
	Tasks []Snapshot
	Total int64
}

type Store interface {
	Create(ctx context.Context, snapshot Snapshot, title string, prompt string, requestPayload []byte, planType string) error
	UpdateRunning(ctx context.Context, asyncID string, startedAt time.Time) error
	UpdateConversationID(ctx context.Context, asyncID string, conversationID *string, updatedAt time.Time) error
	UpdateProgress(ctx context.Context, asyncID string, chunks []agent.ChatChunk, result string, updatedAt time.Time) error
	UpdatePhaseSummaries(ctx context.Context, asyncID string, summaries []PhaseSummary, currentSummary string, updatedAt time.Time) error
	UpdateSucceeded(ctx context.Context, asyncID string, result string, completedAt time.Time) error
	UpdateFailed(ctx context.Context, asyncID string, taskError TaskError, completedAt time.Time) error
	Get(ctx context.Context, asyncID string, userID uint) (Snapshot, bool, error)
	List(ctx context.Context, userID uint, offset int, limit int) (ListResult, error)
	Delete(ctx context.Context, asyncID string, userID uint) (bool, error)
	MarkInterrupted(ctx context.Context, completedAt time.Time) error
}

type GormStore struct {
	db *gorm.DB
}

func NewGormStore(db *gorm.DB) *GormStore {
	if db == nil {
		return nil
	}
	return &GormStore{db: db}
}

func (s *GormStore) Create(ctx context.Context, snapshot Snapshot, title string, prompt string, requestPayload []byte, planType string) error {
	asyncUUID, err := uuid.Parse(snapshot.AsyncID)
	if err != nil {
		return fmt.Errorf("parse async id: %w", err)
	}
	var convUUID *uuid.UUID
	if snapshot.ConversationID != nil && strings.TrimSpace(*snapshot.ConversationID) != "" {
		parsed, err := uuid.Parse(*snapshot.ConversationID)
		if err != nil {
			return fmt.Errorf("parse conversation id: %w", err)
		}
		convUUID = &parsed
	}
	if len(requestPayload) == 0 {
		requestPayload = []byte(`{}`)
	}
	if strings.TrimSpace(planType) == "" {
		planType = defaultPlanType
	}
	row := model.AsyncPlanTask{
		AsyncID:        asyncUUID,
		UserID:         snapshot.UserID,
		ConversationID: convUUID,
		Title:          title,
		Prompt:         prompt,
		RequestPayload: datatypes.JSON(requestPayload),
		PlanType:       planType,
		Status:         string(snapshot.Status),
		Chunks:         datatypes.JSON([]byte(`[]`)),
		Result:         snapshot.Result,
		PhaseSummaries: datatypes.JSON([]byte(`[]`)),
		CurrentSummary: snapshot.CurrentSummary,
		CreatedAt:      snapshot.CreatedAt,
		StartedAt:      snapshot.StartedAt,
		UpdatedAt:      snapshot.UpdatedAt,
		CompletedAt:    snapshot.CompletedAt,
	}
	if row.Title == "" {
		row.Title = titleFromPrompt(prompt)
	}
	if row.Prompt == "" {
		row.Prompt = row.Title
	}
	return s.db.WithContext(ctx).Create(&row).Error
}

func (s *GormStore) UpdateRunning(ctx context.Context, asyncID string, startedAt time.Time) error {
	return s.updateByAsyncID(ctx, asyncID, map[string]any{
		"status":     string(StatusRunning),
		"started_at": startedAt,
		"updated_at": startedAt,
	})
}

func (s *GormStore) UpdateConversationID(ctx context.Context, asyncID string, conversationID *string, updatedAt time.Time) error {
	updates := map[string]any{"updated_at": updatedAt}
	if conversationID == nil || strings.TrimSpace(*conversationID) == "" {
		updates["conversation_id"] = nil
	} else {
		parsed, err := uuid.Parse(*conversationID)
		if err != nil {
			return fmt.Errorf("parse conversation id: %w", err)
		}
		updates["conversation_id"] = parsed
	}
	return s.updateByAsyncID(ctx, asyncID, updates)
}

func (s *GormStore) UpdateProgress(ctx context.Context, asyncID string, chunks []agent.ChatChunk, result string, updatedAt time.Time) error {
	encoded, err := json.Marshal(chunks)
	if err != nil {
		return fmt.Errorf("marshal chunks: %w", err)
	}
	return s.updateByAsyncID(ctx, asyncID, map[string]any{
		"chunks":     datatypes.JSON(encoded),
		"result":     result,
		"updated_at": updatedAt,
	})
}

func (s *GormStore) UpdatePhaseSummaries(ctx context.Context, asyncID string, summaries []PhaseSummary, currentSummary string, updatedAt time.Time) error {
	if summaries == nil {
		summaries = []PhaseSummary{}
	}
	encoded, err := json.Marshal(summaries)
	if err != nil {
		return fmt.Errorf("marshal phase summaries: %w", err)
	}
	return s.updateByAsyncID(ctx, asyncID, map[string]any{
		"phase_summaries": datatypes.JSON(encoded),
		"current_summary": currentSummary,
		"updated_at":      updatedAt,
	})
}

func (s *GormStore) UpdateSucceeded(ctx context.Context, asyncID string, result string, completedAt time.Time) error {
	return s.updateByAsyncID(ctx, asyncID, map[string]any{
		"status":       string(StatusSucceeded),
		"result":       result,
		"updated_at":   completedAt,
		"completed_at": completedAt,
		"error":        nil,
	})
}

func (s *GormStore) UpdateFailed(ctx context.Context, asyncID string, taskError TaskError, completedAt time.Time) error {
	encoded, err := json.Marshal(taskError)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}
	return s.updateByAsyncID(ctx, asyncID, map[string]any{
		"status":       string(StatusFailed),
		"error":        datatypes.JSON(encoded),
		"updated_at":   completedAt,
		"completed_at": completedAt,
	})
}

func (s *GormStore) Get(ctx context.Context, asyncID string, userID uint) (Snapshot, bool, error) {
	asyncUUID, err := uuid.Parse(asyncID)
	if err != nil {
		return Snapshot{}, false, fmt.Errorf("parse async id: %w", err)
	}
	var row model.AsyncPlanTask
	err = s.db.WithContext(ctx).Where("async_id = ? AND user_id = ?", asyncUUID, userID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Snapshot{}, false, nil
	}
	if err != nil {
		return Snapshot{}, false, err
	}
	snapshot, err := snapshotFromModel(row)
	if err != nil {
		return Snapshot{}, false, err
	}
	return snapshot, true, nil
}

func (s *GormStore) List(ctx context.Context, userID uint, offset int, limit int) (ListResult, error) {
	var total int64
	base := s.db.WithContext(ctx).Model(&model.AsyncPlanTask{}).Where("user_id = ?", userID)
	if err := base.Count(&total).Error; err != nil {
		return ListResult{}, err
	}
	var rows []model.AsyncPlanTask
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("updated_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return ListResult{}, err
	}
	tasks := make([]Snapshot, 0, len(rows))
	for _, row := range rows {
		snapshot, err := snapshotFromModel(row)
		if err != nil {
			return ListResult{}, err
		}
		tasks = append(tasks, snapshot)
	}
	return ListResult{Tasks: tasks, Total: total}, nil
}

func (s *GormStore) Delete(ctx context.Context, asyncID string, userID uint) (bool, error) {
	asyncUUID, err := uuid.Parse(asyncID)
	if err != nil {
		return false, fmt.Errorf("parse async id: %w", err)
	}
	res := s.db.WithContext(ctx).Where("async_id = ? AND user_id = ?", asyncUUID, userID).Delete(&model.AsyncPlanTask{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (s *GormStore) MarkInterrupted(ctx context.Context, completedAt time.Time) error {
	errorPayload, err := json.Marshal(TaskError{ErrCode: constants.CodeRequestFailed, ErrMsg: interruptedAfterRestart})
	if err != nil {
		return fmt.Errorf("marshal interrupted error: %w", err)
	}
	return s.db.WithContext(ctx).Model(&model.AsyncPlanTask{}).
		Where("status IN ?", []string{string(StatusPending), string(StatusRunning)}).
		Updates(map[string]any{
			"status":       string(StatusFailed),
			"error":        datatypes.JSON(errorPayload),
			"updated_at":   completedAt,
			"completed_at": completedAt,
		}).Error
}

func (s *GormStore) updateByAsyncID(ctx context.Context, asyncID string, updates map[string]any) error {
	asyncUUID, err := uuid.Parse(asyncID)
	if err != nil {
		return fmt.Errorf("parse async id: %w", err)
	}
	return s.db.WithContext(ctx).Model(&model.AsyncPlanTask{}).Where("async_id = ?", asyncUUID).Updates(updates).Error
}

func snapshotFromModel(row model.AsyncPlanTask) (Snapshot, error) {
	var chunks []agent.ChatChunk
	if len(row.Chunks) > 0 {
		if err := json.Unmarshal(row.Chunks, &chunks); err != nil {
			return Snapshot{}, fmt.Errorf("unmarshal chunks: %w", err)
		}
	}
	var phaseSummaries []PhaseSummary
	if len(row.PhaseSummaries) > 0 && string(row.PhaseSummaries) != "null" {
		if err := json.Unmarshal(row.PhaseSummaries, &phaseSummaries); err != nil {
			return Snapshot{}, fmt.Errorf("unmarshal phase summaries: %w", err)
		}
	}
	if phaseSummaries == nil {
		phaseSummaries = []PhaseSummary{}
	}
	var taskError *TaskError
	if len(row.Error) > 0 && string(row.Error) != "null" {
		var decoded TaskError
		if err := json.Unmarshal(row.Error, &decoded); err != nil {
			return Snapshot{}, fmt.Errorf("unmarshal error: %w", err)
		}
		taskError = &decoded
	}
	var convID *string
	if row.ConversationID != nil {
		value := row.ConversationID.String()
		convID = &value
	}
	planType := strings.TrimSpace(row.PlanType)
	if planType == "" {
		planType = defaultPlanType
	}
	return cloneSnapshot(Snapshot{
		AsyncID:        row.AsyncID.String(),
		PlanType:       planType,
		Status:         Status(row.Status),
		UserID:         row.UserID,
		ConversationID: convID,
		Title:          row.Title,
		Prompt:         row.Prompt,
		Chunks:         chunks,
		Result:         row.Result,
		PhaseSummaries: phaseSummaries,
		CurrentSummary: row.CurrentSummary,
		Error:          taskError,
		CreatedAt:      row.CreatedAt,
		StartedAt:      row.StartedAt,
		UpdatedAt:      row.UpdatedAt,
		CompletedAt:    row.CompletedAt,
	}), nil
}

func requestPayloadFromMessages(conversationID *string, messages []*schema.Message) []byte {
	payload := struct {
		ConversationID *string           `json:"conversation_id,omitempty"`
		Messages       []*schema.Message `json:"messages"`
	}{ConversationID: conversationID, Messages: messages}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return []byte(`{}`)
	}
	return encoded
}

func promptFromMessages(messages []*schema.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i] == nil || messages[i].Role != schema.User {
			continue
		}
		if text := strings.TrimSpace(messages[i].Content); text != "" {
			return text
		}
	}
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i] != nil && strings.TrimSpace(messages[i].Content) != "" {
			return strings.TrimSpace(messages[i].Content)
		}
	}
	return "异步规划任务"
}

func titleFromPrompt(prompt string) string {
	compact := strings.Join(strings.Fields(strings.TrimSpace(prompt)), " ")
	if compact == "" {
		return "异步规划任务"
	}
	const maxRunes = 255
	if utf8.RuneCountInString(compact) <= maxRunes {
		return compact
	}
	runes := []rune(compact)
	return string(runes[:maxRunes])
}
