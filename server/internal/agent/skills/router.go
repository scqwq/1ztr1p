package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// RouteResult 是给 executor 消费的标准化路由结果。
// PrimarySkills 有顺序：第 0 个是主导技能，后面的技能是协同目标。
type RouteResult struct {
	PrimarySkills []string `json:"primary_skills,omitempty"`
	Addons        []string `json:"addons,omitempty"`
	Confidence    float64  `json:"confidence,omitempty"`
	NeedFollowup  bool     `json:"need_followup,omitempty"`
	Reason        string   `json:"reason,omitempty"`
	Source        string   `json:"source,omitempty"`
}

// llmPrimaryPayload 是主技能路由提示词要求 LLM 返回的原始 JSON 结构。
type llmPrimaryPayload struct {
	PrimarySkills []string `json:"primary_skills"`
	Confidence    float64  `json:"confidence"`
	NeedFollowup  bool     `json:"need_followup"`
	Reason        string   `json:"reason"`
}

// llmAddonPayload 是 addon 路由提示词要求 LLM 返回的原始 JSON 结构。
type llmAddonPayload struct {
	Addons     []string `json:"addons"`
	Confidence float64  `json:"confidence"`
	Reason     string   `json:"reason"`
}

// Router 负责决定这一轮对话应该启用哪些主技能和附加技能。
type Router struct {
	model                 model.BaseChatModel
	registry              Registry
	logger                *slog.Logger
	jsonOutputTriggerWord string
}

// NewRouter 在创建时把路由模型和技能注册表一起注入进来。
func NewRouter(chatModel model.BaseChatModel, agentCfg config.AgentConfig, logger *slog.Logger) *Router {
	return &Router{
		model:                 chatModel,
		registry:              NewRegistry(),
		logger:                logger,
		jsonOutputTriggerWord: strings.TrimSpace(agentCfg.JSONOutputTriggerKeyword),
	}
}

// Route 会先抽取最近一条有效用户消息，再交给路由模型判断技能。
// 如果没有输入、没有模型、或者路由失败，就回退到默认技能。
func (r *Router) Route(ctx context.Context, messages []*schema.Message) (RouteResult, error) {
	text := latestUserText(messages)
	if text == "" {
		return r.applyForcedAddons(text, r.defaultRoute("empty_input")), nil
	}
	if r.model == nil {
		return r.applyForcedAddons(text, r.defaultRoute("no_router_model")), nil
	}

	result, err := r.routeByLLM(ctx, text)
	if err != nil {
		if r.logger != nil {
			r.logger.WarnContext(ctx, "skill_llm_router_failed", slog.Any("error", err))
		}
		return r.applyForcedAddons(text, r.defaultRoute("llm_router_failed")), nil
	}
	return r.applyForcedAddons(text, result), nil
}

// routeByLLM 会并发执行主技能路由和 addon 路由，
// 因为它们本质上是对同一条用户消息做两类互不依赖的分类任务。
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

	// 主技能置信度决定整条路由结果是否值得采用。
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

	// 把主技能和 addon 的理由都保留下来，方便 executor 拼进最终提示词里。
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

// routePrimaryByLLM 负责让模型判断这一轮的一个或多个主任务。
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

// routeAddonsByLLM 负责让模型补充预算、天气这类附加约束。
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

// primaryRouterPrompt 把模型限制在当前已知的主技能集合里做选择。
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

// addonRouterPrompt 把模型限制在当前已知的 addon 技能集合里做选择。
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

// defaultRoute 是路由不可用时的安全兜底结果。
func (r *Router) defaultRoute(reason string) RouteResult {
	return RouteResult{
		PrimarySkills: []string{NormalChatSkill},
		Addons:        nil,
		Confidence:    1,
		Reason:        reason,
		Source:        "default",
	}
}

// parseLLMPrimaryPayload 会从模型输出里提取第一个 JSON 对象并反序列化。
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

// parseLLMAddonPayload 会从模型输出里提取第一个 JSON 对象并反序列化。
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

// extractJSONObject 允许模型在 JSON 外面包一层 markdown 代码块或说明文本，
// 最终只截取最外层的 JSON 对象。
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

// normalizePrimarySkills 会清洗主技能列表：
// 去掉非法值、去重，并在存在更具体技能时移除 normal_chat_skill。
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

// normalizeAddons 只保留合法 addon，并保持第一次出现时的顺序。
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

func (r *Router) applyForcedAddons(content string, result RouteResult) RouteResult {
	if !r.shouldForceJSONOutputAddon(content) {
		result.Addons = r.normalizeAddons(result.Addons)
		return result
	}
	result.Addons = append(result.Addons, JSONOutputAddonSkill)
	result.Addons = r.normalizeAddons(result.Addons)
	if strings.TrimSpace(result.Reason) == "" {
		result.Reason = "addons: json output trigger keyword matched"
	} else {
		result.Reason += " | addons: json output trigger keyword matched"
	}
	return result
}

func (r *Router) shouldForceJSONOutputAddon(content string) bool {
	keyword := strings.TrimSpace(r.jsonOutputTriggerWord)
	if keyword == "" {
		return false
	}
	return strings.Contains(strings.ToLower(content), strings.ToLower(keyword))
}

// latestUserText 从后往前找最近一条非空用户消息。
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
