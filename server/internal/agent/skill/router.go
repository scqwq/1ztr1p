package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type RouteResult struct {
	PrimarySkill string   `json:"primary_skill"`
	Addons       []string `json:"addons,omitempty"`
	Confidence   float64  `json:"confidence,omitempty"`
	NeedFollowup bool     `json:"need_followup,omitempty"`
	Reason       string   `json:"reason,omitempty"`
	Source       string   `json:"source,omitempty"`
}

type llmRoutePayload struct {
	PrimarySkill string   `json:"primary_skill"`
	Addons       []string `json:"addons"`
	Confidence   float64  `json:"confidence"`
	NeedFollowup bool     `json:"need_followup"`
	Reason       string   `json:"reason"`
}

type Router struct {
	model    model.BaseChatModel
	registry Registry
	logger   *slog.Logger
}

func NewRouter(chatModel model.BaseChatModel, logger *slog.Logger) *Router {
	return &Router{
		model:    chatModel,
		registry: NewRegistry(),
		logger:   logger,
	}
}

func (r *Router) Route(ctx context.Context, messages []*schema.Message) (RouteResult, error) {
	text := latestUserText(messages)
	if text == "" {
		return r.defaultRoute("empty_input"), nil
	}

	if result, ok := r.routeByBackendRules(text); ok {
		return result, nil
	}

	if r.model == nil {
		return r.defaultRoute("no_router_model"), nil
	}

	result, err := r.routeByLLM(ctx, text)
	if err != nil {
		if r.logger != nil {
			r.logger.WarnContext(ctx, "skill_llm_router_failed", slog.Any("error", err))
		}
		return r.defaultRoute("llm_router_failed"), nil
	}
	return result, nil
}

func (r *Router) routeByBackendRules(content string) (RouteResult, bool) {
	normalized := strings.ToLower(content)

	bestScore := 0
	bestPriority := -1
	selected := ""
	for _, def := range r.registry.PrimaryDefinitions() {
		if def.Name == NormalChatSkill {
			continue
		}
		score := keywordScore(normalized, def.Keywords)
		if score == 0 {
			continue
		}
		if score > bestScore || (score == bestScore && def.Priority > bestPriority) {
			bestScore = score
			bestPriority = def.Priority
			selected = def.Name
		}
	}

	if selected == "" {
		return RouteResult{}, false
	}

	addons := make([]string, 0)
	for _, def := range r.registry.AddonDefinitions() {
		if keywordScore(normalized, def.Keywords) > 0 {
			addons = append(addons, def.Name)
		}
	}

	return RouteResult{
		PrimarySkill: selected,
		Addons:       addons,
		Confidence:   1,
		Reason:       "matched backend keyword rules",
		Source:       "backend_rule",
	}, true
}

func (r *Router) routeByLLM(ctx context.Context, content string) (RouteResult, error) {
	systemPrompt := r.llmRouterPrompt()
	msg, err := r.model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(content),
	})
	if err != nil {
		return RouteResult{}, err
	}
	if msg == nil || strings.TrimSpace(msg.Content) == "" {
		return r.defaultRoute("llm_empty"), nil
	}

	payload, err := parseLLMRoutePayload(msg.Content)
	if err != nil {
		return RouteResult{}, err
	}

	if !r.registry.IsValidPrimary(payload.PrimarySkill) {
		payload.PrimarySkill = NormalChatSkill
	}
	if payload.Confidence < 0 || payload.Confidence > 1 {
		payload.Confidence = 0
	}

	addons := make([]string, 0, len(payload.Addons))
	seen := make(map[string]struct{}, len(payload.Addons))
	for _, addon := range payload.Addons {
		if !r.registry.IsValidAddon(addon) {
			continue
		}
		if _, ok := seen[addon]; ok {
			continue
		}
		seen[addon] = struct{}{}
		addons = append(addons, addon)
	}

	if payload.Confidence < 0.55 {
		return r.defaultRoute("llm_low_confidence"), nil
	}

	return RouteResult{
		PrimarySkill: payload.PrimarySkill,
		Addons:       addons,
		Confidence:   payload.Confidence,
		NeedFollowup: payload.NeedFollowup,
		Reason:       payload.Reason,
		Source:       "llm_router",
	}, nil
}

func (r *Router) llmRouterPrompt() string {
	var b strings.Builder
	b.WriteString("You are a travel skill router for 1zTrip.\n")
	b.WriteString("Choose exactly one primary skill and zero or more addons for the user message.\n")
	b.WriteString("If no specialized skill is necessary, choose normal_chat_skill.\n")
	b.WriteString("Return JSON only with fields primary_skill, addons, confidence, need_followup, reason.\n")
	b.WriteString("Allowed primary skills:\n")
	for _, def := range r.registry.PrimaryDefinitions() {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n")
	}
	b.WriteString("Allowed addons:\n")
	for _, def := range r.registry.AddonDefinitions() {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n")
	}
	b.WriteString(`Example JSON: {"primary_skill":"normal_chat_skill","addons":[],"confidence":0.82,"need_followup":false,"reason":"general travel chat"}`)
	return b.String()
}

func (r *Router) defaultRoute(reason string) RouteResult {
	return RouteResult{
		PrimarySkill: NormalChatSkill,
		Addons:       nil,
		Confidence:   1,
		Reason:       reason,
		Source:       "default",
	}
}

func parseLLMRoutePayload(content string) (llmRoutePayload, error) {
	jsonText, err := extractJSONObject(content)
	if err != nil {
		return llmRoutePayload{}, err
	}

	var payload llmRoutePayload
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return llmRoutePayload{}, fmt.Errorf("unmarshal llm route payload: %w", err)
	}
	return payload, nil
}

func extractJSONObject(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
		trimmed = strings.TrimPrefix(trimmed, "```JSON")
		trimmed = strings.TrimPrefix(trimmed, "```")
		trimmed = strings.TrimSuffix(trimmed, "```")
		trimmed = strings.TrimSpace(trimmed)
	}

	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start == -1 || end == -1 || end < start {
		return "", fmt.Errorf("json object not found in llm router output")
	}
	return trimmed[start : end+1], nil
}

func keywordScore(content string, keywords []string) int {
	score := 0
	for _, keyword := range keywords {
		if keyword == "" {
			continue
		}
		if strings.Contains(content, strings.ToLower(keyword)) {
			score++
		}
	}
	return score
}

func latestUserText(messages []*schema.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		if msg == nil || msg.Role != schema.User {
			continue
		}
		if strings.TrimSpace(msg.Content) != "" {
			return msg.Content
		}
	}
	return ""
}
