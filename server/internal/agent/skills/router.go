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

type RouteResult struct {
	Skills       []string            `json:"skills,omitempty"`
	References   map[string][]string `json:"references,omitempty"`
	Confidence   float64             `json:"confidence,omitempty"`
	NeedFollowup bool                `json:"need_followup,omitempty"`
	Reason       string              `json:"reason,omitempty"`
	Source       string              `json:"source,omitempty"`
}

type llmSkillPayload struct {
	Skills       []string `json:"skills"`
	Confidence   float64  `json:"confidence"`
	NeedFollowup bool     `json:"need_followup"`
	Reason       string   `json:"reason"`
}

type llmReferencePayload struct {
	References []string `json:"references"`
	Confidence float64  `json:"confidence"`
	Reason     string   `json:"reason"`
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
	if result, ok := r.routeByKeywords(ctx, text); ok {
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

func (r *Router) routeByKeywords(ctx context.Context, content string) (RouteResult, bool) {
	normalized := strings.ToLower(strings.TrimSpace(content))
	if normalized == "" {
		return RouteResult{}, false
	}

	selected := make([]string, 0, 2)
	references := make(map[string][]string)
	for _, def := range r.registry.RoutableDefinitions() {
		if def.Name == NormalChatSkill || len(def.Keywords) == 0 {
			continue
		}
		if !containsAnyKeyword(normalized, def.Keywords) {
			continue
		}
		selected = append(selected, def.Name)
		if matched := matchedReferences(normalized, def); len(matched) > 0 {
			references[def.Name] = matched
		}
		if len(selected) >= 2 {
			break
		}
	}
	if len(selected) == 0 {
		return RouteResult{}, false
	}

	if len(references) == 0 {
		references = nil
	}
	result := RouteResult{
		Skills:       selected,
		References:   references,
		Confidence:   0.88,
		NeedFollowup: false,
		Reason:       "matched built-in skill keywords",
		Source:       "keyword_skill_router",
	}
	if r.logger != nil {
		r.logger.InfoContext(ctx, "skill_keyword_router_hit",
			slog.String("skills", strings.Join(selected, ",")),
			slog.Int("reference_count", countReferences(references)),
		)
	}
	return result, true
}

func containsAnyKeyword(content string, keywords []string) bool {
	for _, keyword := range keywords {
		keyword = strings.ToLower(strings.TrimSpace(keyword))
		if keyword != "" && strings.Contains(content, keyword) {
			return true
		}
	}
	return false
}

func matchedReferences(content string, def Definition) []string {
	out := make([]string, 0, len(def.References))
	for _, reference := range def.References {
		if containsAnyKeyword(content, reference.Keywords) {
			out = append(out, reference.Name)
		}
	}
	return out
}

func countReferences(references map[string][]string) int {
	total := 0
	for _, items := range references {
		total += len(items)
	}
	return total
}

func (r *Router) routeByLLM(ctx context.Context, content string) (RouteResult, error) {
	skillPayload, err := r.routeSkillsByLLM(ctx, content)
	if err != nil {
		return RouteResult{}, err
	}

	selectedSkills := r.normalizeSkills(skillPayload.Skills)
	if len(selectedSkills) == 0 {
		selectedSkills = []string{NormalChatSkill}
	}
	if skillPayload.Confidence < 0 || skillPayload.Confidence > 1 {
		skillPayload.Confidence = 0
	}
	if skillPayload.Confidence < 0.55 {
		return r.defaultRoute("llm_low_confidence"), nil
	}

	references, referenceReasons, referenceConfidence, err := r.routeReferencesByLLM(ctx, content, selectedSkills)
	if err != nil {
		return RouteResult{}, err
	}

	confidence := skillPayload.Confidence
	if referenceConfidence > 0 {
		confidence = (skillPayload.Confidence + referenceConfidence) / 2
	}

	reasons := make([]string, 0, 1+len(referenceReasons))
	if strings.TrimSpace(skillPayload.Reason) != "" {
		reasons = append(reasons, "skills: "+strings.TrimSpace(skillPayload.Reason))
	}
	reasons = append(reasons, referenceReasons...)

	return RouteResult{
		Skills:       selectedSkills,
		References:   references,
		Confidence:   confidence,
		NeedFollowup: skillPayload.NeedFollowup,
		Reason:       strings.Join(reasons, " | "),
		Source:       "llm_skill_reference_router",
	}, nil
}

func (r *Router) routeSkillsByLLM(ctx context.Context, content string) (llmSkillPayload, error) {
	msg, err := r.model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(r.skillRouterPrompt()),
		schema.UserMessage(content),
	})
	if err != nil {
		return llmSkillPayload{}, err
	}
	if msg == nil || strings.TrimSpace(msg.Content) == "" {
		return llmSkillPayload{}, nil
	}
	return parseLLMSkillPayload(msg.Content)
}

func (r *Router) routeReferencesByLLM(ctx context.Context, content string, skills []string) (map[string][]string, []string, float64, error) {
	if len(skills) == 0 {
		return nil, nil, 0, nil
	}

	references := make(map[string][]string, len(skills))
	reasons := make([]string, 0, len(skills))
	confidences := make([]float64, 0, len(skills))
	var mu sync.Mutex
	errs := make(chan error, len(skills))
	var wg sync.WaitGroup

	for _, skillName := range skills {
		def := r.registry.MustDefinition(skillName)
		if len(def.References) == 0 {
			continue
		}
		wg.Add(1)
		go func(definition Definition) {
			defer wg.Done()
			payload, err := r.routeSingleSkillReferencesByLLM(ctx, content, definition)
			if err != nil {
				errs <- err
				return
			}

			selected := r.normalizeReferences(definition.Name, payload.References)
			mu.Lock()
			if len(selected) > 0 {
				references[definition.Name] = selected
			}
			if strings.TrimSpace(payload.Reason) != "" {
				reasons = append(reasons, definition.Name+": "+strings.TrimSpace(payload.Reason))
			}
			if payload.Confidence >= 0 && payload.Confidence <= 1 {
				confidences = append(confidences, payload.Confidence)
			}
			mu.Unlock()
		}(def)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return nil, nil, 0, err
		}
	}

	if len(confidences) == 0 {
		return references, reasons, 0, nil
	}
	var total float64
	for _, value := range confidences {
		total += value
	}
	return references, reasons, total / float64(len(confidences)), nil
}

func (r *Router) routeSingleSkillReferencesByLLM(ctx context.Context, content string, def Definition) (llmReferencePayload, error) {
	msg, err := r.model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(r.referenceRouterPrompt(def)),
		schema.UserMessage(content),
	})
	if err != nil {
		return llmReferencePayload{}, err
	}
	if msg == nil || strings.TrimSpace(msg.Content) == "" {
		return llmReferencePayload{}, nil
	}
	return parseLLMReferencePayload(msg.Content)
}

func (r *Router) skillRouterPrompt() string {
	var b strings.Builder
	b.WriteString("You are a travel skill router for 1zTrip.\n")
	b.WriteString("Choose one or more top-level skills for the user message.\n")
	b.WriteString("The order matters: put the lead skill first, then any supporting skill.\n")
	b.WriteString("Use multiple skills only when the user clearly has multiple coupled travel tasks, such as transport plus hotel.\n")
	b.WriteString("If no specialized skill is necessary, return only normal_chat_skill.\n")
	b.WriteString("Return JSON only with fields skills, confidence, need_followup, reason.\n")
	b.WriteString("Allowed skills:\n")
	for _, def := range r.registry.RoutableDefinitions() {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n")
	}
	b.WriteString(`Example JSON: {"skills":["transport_compare_skill","hotel_selection_skill"],"confidence":0.88,"need_followup":false,"reason":"the user wants both transport comparison and hotel advice for the same trip"}`)
	return b.String()
}

func (r *Router) referenceRouterPrompt(def Definition) string {
	var b strings.Builder
	b.WriteString("You are a travel skill reference router for 1zTrip.\n")
	b.WriteString("A top-level skill has already been chosen.\n")
	b.WriteString("Choose zero or more internal references for that skill that best match the user's requested detail, constraints, and optimization target.\n")
	b.WriteString("Only choose references from the allowed set below.\n")
	b.WriteString("Return JSON only with fields references, confidence, reason.\n")
	b.WriteString("Top-level skill: ")
	b.WriteString(def.Name)
	b.WriteString("\n")
	b.WriteString("Allowed references:\n")
	for _, reference := range def.References {
		b.WriteString("- ")
		b.WriteString(reference.Name)
		b.WriteString(": ")
		b.WriteString(reference.Description)
		b.WriteString("\n")
	}
	b.WriteString(`Example JSON: {"references":["detailed-trip-planning","value-trip-planning"],"confidence":0.81,"reason":"the user wants a concrete itinerary with cost-efficiency"}`)
	return b.String()
}

func (r *Router) defaultRoute(reason string) RouteResult {
	return RouteResult{
		Skills:     []string{NormalChatSkill},
		References: nil,
		Confidence: 1,
		Reason:     reason,
		Source:     "default",
	}
}

func parseLLMSkillPayload(content string) (llmSkillPayload, error) {
	jsonText, err := extractJSONObject(content)
	if err != nil {
		return llmSkillPayload{}, err
	}
	var payload llmSkillPayload
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return llmSkillPayload{}, fmt.Errorf("unmarshal llm skill route payload: %w", err)
	}
	return payload, nil
}

func parseLLMReferencePayload(content string) (llmReferencePayload, error) {
	jsonText, err := extractJSONObject(content)
	if err != nil {
		return llmReferencePayload{}, err
	}
	var payload llmReferencePayload
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return llmReferencePayload{}, fmt.Errorf("unmarshal llm reference route payload: %w", err)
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

func (r *Router) normalizeSkills(skills []string) []string {
	if len(skills) == 0 {
		return nil
	}
	out := make([]string, 0, len(skills))
	seen := make(map[string]struct{}, len(skills))
	for _, name := range skills {
		if !r.registry.IsValidSkill(name) {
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

func (r *Router) normalizeReferences(skillName string, references []string) []string {
	if len(references) == 0 {
		return nil
	}
	out := make([]string, 0, len(references))
	seen := make(map[string]struct{}, len(references))
	for _, reference := range references {
		if !r.registry.IsValidReference(skillName, reference) {
			continue
		}
		if _, ok := seen[reference]; ok {
			continue
		}
		seen[reference] = struct{}{}
		out = append(out, reference)
	}
	return out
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
