package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// RouteResult is the normalized routing output consumed by the executor.
// PrimarySkills is ordered: index 0 is the lead skill and the rest are co-objectives.
type RouteResult struct {
	PrimarySkills []string `json:"primary_skills,omitempty"`
	Addons        []string `json:"addons,omitempty"`
	Confidence    float64  `json:"confidence,omitempty"`
	NeedFollowup  bool     `json:"need_followup,omitempty"`
	Reason        string   `json:"reason,omitempty"`
	Source        string   `json:"source,omitempty"`
}

// llmPrimaryPayload is the raw JSON shape requested from the primary-skill router prompt.
type llmPrimaryPayload struct {
	PrimarySkills []string `json:"primary_skills"`
	Confidence    float64  `json:"confidence"`
	NeedFollowup  bool     `json:"need_followup"`
	Reason        string   `json:"reason"`
}

// llmAddonPayload is the raw JSON shape requested from the addon router prompt.
type llmAddonPayload struct {
	Addons     []string `json:"addons"`
	Confidence float64  `json:"confidence"`
	Reason     string   `json:"reason"`
}

// Router decides which primary and addon skills should be active for a turn.
type Router struct {
	model    model.BaseChatModel
	registry Registry
	logger   *slog.Logger
}

// NewRouter wires the routing model and skill registry.
func NewRouter(chatModel model.BaseChatModel, logger *slog.Logger) *Router {
	return &Router{
		model:    chatModel,
		registry: NewRegistry(),
		logger:   logger,
	}
}

// Route extracts the latest user message and asks the router model to classify skills.
// It falls back to the default skill when input, model, or routing is unavailable.
func (r *Router) Route(ctx context.Context, messages []*schema.Message) (RouteResult, error) {
	text := latestUserText(messages)
	if text == "" {
		return r.defaultRoute("empty_input"), nil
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

// routeByLLM runs primary-skill and addon routing concurrently because they are
// independent classifications over the same user message.
func (r *Router) routeByLLM(ctx context.Context, content string) (RouteResult, error) {
	var (
		primary llmPrimaryPayload
		addon   llmAddonPayload
		errs    = make(chan error, 2)
		wg      sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		payload, err := r.routePrimaryByLLM(ctx, content)
		if err != nil {
			errs <- err
			return
		}
		primary = payload
	}()
	go func() {
		defer wg.Done()
		payload, err := r.routeAddonsByLLM(ctx, content)
		if err != nil {
			errs <- err
			return
		}
		addon = payload
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return RouteResult{}, err
		}
	}

	// Primary-skill confidence determines whether the route is worth using.
	primarySkills := r.normalizePrimarySkills(primary.PrimarySkills)
	if len(primarySkills) == 0 {
		primarySkills = []string{NormalChatSkill}
	}
	if primary.Confidence < 0 || primary.Confidence > 1 {
		primary.Confidence = 0
	}
	if addon.Confidence < 0 || addon.Confidence > 1 {
		addon.Confidence = 0
	}
	if primary.Confidence < 0.55 {
		return r.defaultRoute("llm_low_confidence"), nil
	}

	confidence := primary.Confidence
	if addon.Confidence > 0 {
		confidence = (primary.Confidence + addon.Confidence) / 2
	}

	// Preserve both primary and addon reasons so the executor can include them in the prompt.
	reasons := make([]string, 0, 2)
	if strings.TrimSpace(primary.Reason) != "" {
		reasons = append(reasons, "primary: "+strings.TrimSpace(primary.Reason))
	}
	if strings.TrimSpace(addon.Reason) != "" {
		reasons = append(reasons, "addons: "+strings.TrimSpace(addon.Reason))
	}

	return RouteResult{
		PrimarySkills: primarySkills,
		Addons:        r.normalizeAddons(addon.Addons),
		Confidence:    confidence,
		NeedFollowup:  primary.NeedFollowup,
		Reason:        strings.Join(reasons, " | "),
		Source:        "llm_parallel_router",
	}, nil
}

// routePrimaryByLLM asks the model to classify one or more primary tasks for this turn.
func (r *Router) routePrimaryByLLM(ctx context.Context, content string) (llmPrimaryPayload, error) {
	msg, err := r.model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(r.primaryRouterPrompt()),
		schema.UserMessage(content),
	})
	if err != nil {
		return llmPrimaryPayload{}, err
	}
	if msg == nil || strings.TrimSpace(msg.Content) == "" {
		return llmPrimaryPayload{}, nil
	}
	return parseLLMPrimaryPayload(msg.Content)
}

// routeAddonsByLLM asks the model to classify supplemental constraints such as weather or budget.
func (r *Router) routeAddonsByLLM(ctx context.Context, content string) (llmAddonPayload, error) {
	msg, err := r.model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(r.addonRouterPrompt()),
		schema.UserMessage(content),
	})
	if err != nil {
		return llmAddonPayload{}, err
	}
	if msg == nil || strings.TrimSpace(msg.Content) == "" {
		return llmAddonPayload{}, nil
	}
	return parseLLMAddonPayload(msg.Content)
}

// primaryRouterPrompt constrains the model to choose from known primary skills.
func (r *Router) primaryRouterPrompt() string {
	var b strings.Builder
	b.WriteString("You are a travel primary-skill router for 1zTrip.\n")
	b.WriteString("Choose one or more primary skills for the user message.\n")
	b.WriteString("The order matters: put the lead skill first, then any supporting primary skills.\n")
	b.WriteString("Use multiple primary skills only when the user clearly has multiple coupled travel tasks, such as transport plus hotel.\n")
	b.WriteString("If no specialized skill is necessary, return only normal_chat_skill.\n")
	b.WriteString("Return JSON only with fields primary_skills, confidence, need_followup, reason.\n")
	b.WriteString("Allowed primary skills:\n")
	for _, def := range r.registry.PrimaryDefinitions() {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n")
	}
	b.WriteString(`Example JSON: {"primary_skills":["transport_compare_skill","hotel_selection_skill"],"confidence":0.88,"need_followup":false,"reason":"the user wants both transport comparison and hotel advice for the same trip"}`)
	return b.String()
}

// addonRouterPrompt constrains the model to choose from known addon skills.
func (r *Router) addonRouterPrompt() string {
	var b strings.Builder
	b.WriteString("You are an addon-skill router for 1zTrip.\n")
	b.WriteString("Choose zero or more addon skills that should supplement the main answer.\n")
	b.WriteString("Only select addons that materially constrain or improve the response.\n")
	b.WriteString("Return JSON only with fields addons, confidence, reason.\n")
	b.WriteString("Allowed addons:\n")
	for _, def := range r.registry.AddonDefinitions() {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n")
	}
	b.WriteString(`Example JSON: {"addons":["weather_check_addon","budget_control_addon"],"confidence":0.81,"reason":"the user explicitly asked about weather and budget"}`)
	return b.String()
}

// defaultRoute is the safe fallback when routing is unavailable.
func (r *Router) defaultRoute(reason string) RouteResult {
	return RouteResult{
		PrimarySkills: []string{NormalChatSkill},
		Addons:        nil,
		Confidence:    1,
		Reason:        reason,
		Source:        "default",
	}
}

// parseLLMPrimaryPayload extracts and decodes the first JSON object from model output.
func parseLLMPrimaryPayload(content string) (llmPrimaryPayload, error) {
	jsonText, err := extractJSONObject(content)
	if err != nil {
		return llmPrimaryPayload{}, err
	}
	var payload llmPrimaryPayload
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return llmPrimaryPayload{}, fmt.Errorf("unmarshal llm primary route payload: %w", err)
	}
	return payload, nil
}

// parseLLMAddonPayload extracts and decodes the first JSON object from model output.
func parseLLMAddonPayload(content string) (llmAddonPayload, error) {
	jsonText, err := extractJSONObject(content)
	if err != nil {
		return llmAddonPayload{}, err
	}
	var payload llmAddonPayload
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return llmAddonPayload{}, fmt.Errorf("unmarshal llm addon route payload: %w", err)
	}
	return payload, nil
}

// extractJSONObject accepts model output wrapped in markdown fences or prose and
// returns the outermost JSON object.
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

// normalizePrimarySkills removes invalid or duplicated values and drops
// normal_chat_skill when more specific skills are present.
func (r *Router) normalizePrimarySkills(skills []string) []string {
	if len(skills) == 0 {
		return nil
	}
	out := make([]string, 0, len(skills))
	seen := make(map[string]struct{}, len(skills))
	for _, name := range skills {
		if !r.registry.IsValidPrimary(name) {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	if len(out) == 0 {
		return nil
	}
	if len(out) > 1 && out[0] == NormalChatSkill {
		out = out[1:]
	}
	if len(out) == 0 {
		return []string{NormalChatSkill}
	}
	return out
}

// normalizeAddons keeps valid addons in first-seen order.
func (r *Router) normalizeAddons(addons []string) []string {
	if len(addons) == 0 {
		return nil
	}
	out := make([]string, 0, len(addons))
	seen := make(map[string]struct{}, len(addons))
	for _, addon := range addons {
		if !r.registry.IsValidAddon(addon) {
			continue
		}
		if _, ok := seen[addon]; ok {
			continue
		}
		seen[addon] = struct{}{}
		out = append(out, addon)
	}
	return out
}

// latestUserText scans backward for the latest non-empty user message.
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
