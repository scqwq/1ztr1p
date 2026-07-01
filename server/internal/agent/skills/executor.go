package skill

import (
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
)

/*
是执行层，将router.go产出的路由结果 最终编译成 给LLM 的prompt
*/

// 顶级 system prompt
const runtimeFrameworkPrompt = `
You are operating inside 1zTrip's skill-driven execution framework.
Always follow the selected primary skill as the main policy for this request.
Treat addon skills as supplemental constraints and checks.
Prioritize safety, correctness, tool efficiency, and clear travel guidance.
When location-specific downstream tools need a Location ID, first use the "city-search" tool.
Before calling a tool, check conversation memory for recent equivalent tool results from the last 20 minutes and reuse them when still valid.
`

type Executor struct {
	registry Registry
}

// 直接注入一套技能定义
func NewExecutor() *Executor {
	return &Executor{registry: NewRegistry()}
}

// 把一条 Rusult 编译成完整的 system prompt 字符串
func (e *Executor) BuildPrompt(route RouteResult) string {
	primaries := e.normalizePrimaries(route.PrimarySkills)
	addons := e.normalizeAddons(route.Addons)
	leadPrimary := primaries[0]
	leadPrimaryDef := e.registry.MustDefinition(leadPrimary)

	var b strings.Builder
	b.WriteString(strings.TrimSpace(runtimeFrameworkPrompt))
	b.WriteString("\n\n")
	b.WriteString("Lead primary skill: ")
	b.WriteString(leadPrimaryDef.Name)
	b.WriteString("\n")
	b.WriteString("Lead primary description: ")
	b.WriteString(leadPrimaryDef.Description)
	b.WriteString("\n")
	if len(primaries) > 1 {
		b.WriteString("Active primary skill stack:\n")
		for _, primary := range primaries {
			def := e.registry.MustDefinition(primary)
			b.WriteString("- ")
			b.WriteString(def.Name)
			b.WriteString(": ")
			b.WriteString(def.Description)
			b.WriteString("\n")
		}
	}
	if route.Source != "" {
		b.WriteString("Route source: ")
		b.WriteString(route.Source)
		b.WriteString("\n")
	}
	if route.Reason != "" {
		b.WriteString("Route reason: ")
		b.WriteString(route.Reason)
		b.WriteString("\n")
	}
	if route.Confidence > 0 {
		b.WriteString(fmt.Sprintf("Route confidence: %.2f\n", route.Confidence))
	}
	// 信息不足主动追问开关
	if route.NeedFollowup {
		b.WriteString("The router suggests a follow-up question may be needed before a detailed answer.\n")
	}

	b.WriteString("\nPrimary skill instructions:\n")
	for _, primary := range primaries {
		def := e.registry.MustDefinition(primary)
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(strings.TrimSpace(def.Prompt))
		b.WriteString("\n")
	}

	composition := e.buildPrimaryCompositionGuidance(primaries)
	if composition != "" {
		b.WriteString("\nPrimary composition guidance:\n")
		b.WriteString(composition)
		b.WriteString("\n")
	}

	if len(addons) > 0 {
		b.WriteString("\nActive addon skills:\n")
		for _, addon := range addons {
			def := e.registry.MustDefinition(addon)
			b.WriteString("- ")
			b.WriteString(def.Name)
			b.WriteString(": ")
			b.WriteString(def.Description)
			b.WriteString("\n")
		}

		b.WriteString("\nAddon instructions:\n")
		for _, addon := range addons {
			def := e.registry.MustDefinition(addon)
			b.WriteString("- ")
			b.WriteString(strings.TrimSpace(def.Prompt))
			b.WriteString("\n")
		}
	}

	toolStrategy := make([]string, 0)
	outputRequirements := make([]string, 0)
	for _, primary := range primaries {
		def := e.registry.MustDefinition(primary)
		toolStrategy = dedupeStrings(append(toolStrategy, def.ToolStrategy...))
		outputRequirements = dedupeStrings(append(outputRequirements, def.OutputRequirements...))
	}

	for _, addon := range addons {
		def := e.registry.MustDefinition(addon)
		toolStrategy = dedupeStrings(append(toolStrategy, def.ToolStrategy...))
		outputRequirements = dedupeStrings(append(outputRequirements, def.OutputRequirements...))
	}

	if len(toolStrategy) > 0 {
		b.WriteString("\nTool strategy:\n")
		for _, item := range toolStrategy {
			b.WriteString("- ")
			b.WriteString(item)
			b.WriteString("\n")
		}
	}

	if len(outputRequirements) > 0 {
		b.WriteString("\nOutput requirements:\n")
		for _, item := range outputRequirements {
			b.WriteString("- ")
			b.WriteString(item)
			b.WriteString("\n")
		}
	}

	return strings.TrimSpace(b.String())
}

func (e *Executor) BuildPromptMessages(messages []*schema.Message, route RouteResult) []*schema.Message {
	systemMessage := &schema.Message{
		Role:    schema.System,
		Content: e.BuildPrompt(route),
	}

	out := make([]*schema.Message, 0, len(messages)+1)
	out = append(out, systemMessage)
	out = append(out, messages...)
	return out
}

func (e *Executor) normalizePrimaries(names []string) []string {
	if len(names) == 0 {
		return []string{NormalChatSkill}
	}
	out := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if !e.registry.IsValidPrimary(name) {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	if len(out) == 0 {
		return []string{NormalChatSkill}
	}
	if len(out) > 1 && out[0] == NormalChatSkill {
		return out[1:]
	}
	return out
}

func (e *Executor) normalizeAddons(addons []string) []string {
	if len(addons) == 0 {
		return nil
	}
	out := make([]string, 0, len(addons))
	seen := make(map[string]struct{}, len(addons))
	for _, addon := range addons {
		if !e.registry.IsValidAddon(addon) {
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

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func (e *Executor) buildPrimaryCompositionGuidance(primaries []string) string {
	if len(primaries) <= 1 {
		return ""
	}

	has := func(name string) bool {
		for _, primary := range primaries {
			if primary == name {
				return true
			}
		}
		return false
	}

	lines := []string{
		"Treat the first primary skill as the lead workflow and the remaining primary skills as co-objectives that must be satisfied in the same answer.",
		"Do not answer each primary skill in isolation; synthesize one coherent travel recommendation.",
	}

	switch {
	case has(TripPlanningSkill) && has(TransportCompareSkill) && has(HotelSelectionSkill):
		lines = append(lines,
			"Plan the trip flow first, then anchor transport choices to arrival and departure constraints, and finally recommend lodging that supports that itinerary.",
			"End with one integrated recommendation that links itinerary, transport, and lodging trade-offs together.",
		)
	case has(TransportCompareSkill) && has(HotelSelectionSkill):
		lines = append(lines,
			"Compare transport options before finalizing where to stay, because arrival station or airport choice changes the best hotel area.",
			"Recommend hotel areas that reduce the overall transfer burden created by the chosen transport option.",
		)
	case has(TripPlanningSkill) && has(HotelSelectionSkill):
		lines = append(lines,
			"Use the itinerary rhythm to decide which hotel area is most practical instead of recommending lodging in the abstract.",
		)
	case has(TripPlanningSkill) && has(TransportCompareSkill):
		lines = append(lines,
			"Use transport constraints to shape the itinerary, especially on arrival day, departure day, and long-distance transfer segments.",
		)
	default:
		lines = append(lines,
			"When primary skills overlap, resolve them in the order listed and explicitly call out any trade-offs between them.",
		)
	}

	return strings.Join(lines, "\n")
}
