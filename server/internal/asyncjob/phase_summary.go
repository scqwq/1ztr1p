package asyncjob

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/cloudwego/eino/schema"
)

const (
	phaseSummaryMaxTitleRunes   = 32
	phaseSummaryMaxSummaryRunes = 120
)

type PhaseSummary struct {
	PhaseID   string          `json:"phase_id"`
	Title     string          `json:"title"`
	Summary   string          `json:"summary"`
	Status    GraphNodeStatus `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type phaseSummaryPayload struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

var fencedPhaseSummaryPattern = regexp.MustCompile("(?is)```(?:json\\s*)?(\\{.*?\\})\\s*```")

func ParsePhaseSummaryResult(content string) (string, string, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return "", "", errors.New("phase summary is empty")
	}
	if match := fencedPhaseSummaryPattern.FindStringSubmatch(raw); len(match) >= 2 {
		raw = strings.TrimSpace(match[1])
	}
	var payload phaseSummaryPayload
	decoder := json.NewDecoder(bytes.NewReader([]byte(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return "", "", fmt.Errorf("decode phase summary: %w", err)
	}
	title := compactSummaryText(payload.Title, phaseSummaryMaxTitleRunes)
	summary := compactSummaryText(payload.Summary, phaseSummaryMaxSummaryRunes)
	if title == "" || summary == "" {
		return "", "", errors.New("phase summary title and summary are required")
	}
	return title, summary, nil
}

func upsertPhaseSummary(summaries []PhaseSummary, next PhaseSummary) []PhaseSummary {
	for i, item := range summaries {
		if item.PhaseID == next.PhaseID {
			if next.CreatedAt.IsZero() {
				next.CreatedAt = item.CreatedAt
			}
			summaries[i] = next
			return summaries
		}
	}
	return append(summaries, next)
}

func latestPhaseSummaryText(summaries []PhaseSummary) string {
	for i := len(summaries) - 1; i >= 0; i-- {
		if text := strings.TrimSpace(summaries[i].Summary); text != "" {
			return text
		}
	}
	return ""
}

func buildPhaseSummaryMessages(input phaseSummaryInput) []*schema.Message {
	return []*schema.Message{{
		Role: schema.User,
		Content: fmt.Sprintf(`你是简旅行程规划任务的阶段摘要器。请只基于下面已经产生的信息，输出一个严格 JSON 对象，不要使用工具，不要补充新事实、票源、天气、坐标或营业信息。

输出格式必须是：
{"title":"不超过32字的中文阶段标题","summary":"不超过120字的中文阶段摘要"}

阶段：%s（%s）
任务标题：%s
任务状态：%s
原始请求：
%s

阶段已有信息：
%s

当前结构化路线：
%s
`, input.PhaseID, phaseLabel(input.PhaseID), input.Title, input.Status, input.RequestContext, input.ProgressContext, input.RouteContext),
	}}
}

type phaseSummaryInput struct {
	PhaseID         string
	Title           string
	Status          Status
	RequestContext  string
	ProgressContext string
	RouteContext    string
}

func buildPhaseSummaryInput(snapshot Snapshot, requestPayload []byte, phaseID string) phaseSummaryInput {
	requestParts := []string{snapshot.Prompt}
	if len(requestPayload) > 0 && string(requestPayload) != "{}" {
		requestParts = append(requestParts, string(requestPayload))
	}
	progressParts := make([]string, 0, len(snapshot.Chunks)+1)
	for _, chunk := range snapshot.Chunks {
		if chunk.Type == agent.ChunkTypeGenUI {
			continue
		}
		label := string(chunk.Type)
		if chunk.ToolName != "" {
			label += ":" + chunk.ToolName
		}
		if text := compactSummaryText(chunk.Content, 140); text != "" {
			progressParts = append(progressParts, label+" "+text)
		}
	}
	if text := compactSummaryText(stripInternalResultBlocks(snapshot.Result), 900); text != "" {
		progressParts = append(progressParts, text)
	}
	routeContext := ""
	if route := BuildTripRoute(snapshot.Result); route != nil {
		routeContext = compactSummaryText(route.Title+"。"+route.Summary, 260)
	}
	return phaseSummaryInput{
		PhaseID:         phaseID,
		Title:           snapshot.Title,
		Status:          snapshot.Status,
		RequestContext:  compactSummaryText(strings.Join(nonEmptyStrings(requestParts), "\n"), 900),
		ProgressContext: compactSummaryText(strings.Join(nonEmptyStrings(progressParts), "\n"), 1200),
		RouteContext:    routeContext,
	}
}

func stripInternalResultBlocks(result string) string {
	return StripTripRouteBlocks(StripTripChoicesBlocks(StripTicketChoicesBlocks(StripPlanPresentationBlocks(result))))
}

func phaseLabel(phaseID string) string {
	for _, item := range basePhaseTemplates {
		if item.id == phaseID {
			return item.label
		}
	}
	return phaseID
}

func compactSummaryText(value string, maxRunes int) string {
	text := strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if text == "" {
		return ""
	}
	if maxRunes <= 0 || utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	runes := []rune(text)
	return string(runes[:maxRunes])
}

func nonEmptyStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if text := strings.TrimSpace(value); text != "" {
			result = append(result, text)
		}
	}
	return result
}
