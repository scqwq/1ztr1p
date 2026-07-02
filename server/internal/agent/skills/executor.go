package skill

import (
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
)

// Executor compiles router output into the system prompt consumed by the main chat agent.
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

// NewExecutor loads the current skill registry used to expand routes into prompts.
func NewExecutor() *Executor {
	return &Executor{registry: NewRegistry()}
}

// BuildPrompt combines primary skills, addons, route metadata, and tool policy into one system prompt.
func (e *Executor) BuildPrompt(route RouteResult) string {
	primaries := e.normalizePrimaries(route.PrimarySkills)
	addons := e.normalizeAddons(route.Addons)
	plan := e.buildExecutionPlan(primaries, addons)

	var b strings.Builder
	b.WriteString(strings.TrimSpace(runtimeFrameworkPrompt))
	b.WriteString("\n\n")
	b.WriteString("Lead primary skill: ")
	b.WriteString(plan.LeadPrimary.BusinessName)
	b.WriteString("\n")
	b.WriteString("Lead primary description: ")
	b.WriteString(plan.LeadPrimary.Description)
	b.WriteString("\n")
	if len(plan.Skills) > 0 {
		b.WriteString("Recommended Eino skill loading order:\n")
		for index, planned := range plan.Skills {
			b.WriteString(fmt.Sprintf("%d. ", index+1))
			b.WriteString(planned.EinoName)
			b.WriteString(" <- ")
			b.WriteString(planned.BusinessName)
			b.WriteString(" (")
			b.WriteString(planned.Role)
			b.WriteString(")")
			b.WriteString("\n")
		}
	}
	if len(primaries) > 1 {
		b.WriteString("Active business primary skill stack:\n")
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
	// Surface the router's follow-up signal so the execution model considers clarification first.
	if route.NeedFollowup {
		b.WriteString("The router suggests a follow-up question may be needed before a detailed answer.\n")
	}

	b.WriteString("\nSkill execution policy:\n")
	b.WriteString("- Use the Eino `skill` tool to load each recommended skill before drafting the final answer.\n")
	b.WriteString("- Read primary-role skills first, then read addon-role skills as constraints.\n")
	b.WriteString("- Do not dump raw skill content back to the user; absorb it and answer naturally.\n")
	b.WriteString("- If a loaded skill conflicts with the current request, explain the conflict and resolve it conservatively.\n")

	composition := e.buildPrimaryCompositionGuidance(primaries)
	if composition != "" {
		b.WriteString("\nPrimary composition guidance:\n")
		b.WriteString(composition)
		b.WriteString("\n")
	}

	if len(addons) > 0 {
		b.WriteString("\nActive business addon skills:\n")
		for _, addon := range addons {
			def := e.registry.MustDefinition(addon)
			b.WriteString("- ")
			b.WriteString(def.Name)
			b.WriteString(": ")
			b.WriteString(def.Description)
			b.WriteString("\n")
		}

	}

	return strings.TrimSpace(b.String())
}

// BuildPromptMessages prepends the generated system message to the conversation.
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

// normalizePrimaries ensures the executor always has at least one valid primary skill.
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

// normalizeAddons removes invalid or duplicated addons before prompt generation.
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

func (e *Executor) buildExecutionPlan(primaries []string, addons []string) ExecutionPlan {
	planned := make([]PlannedSkill, 0, len(primaries)+len(addons))
	seen := make(map[string]struct{}, len(primaries)+len(addons))

	appendSkill := func(name string, role string) {
		def := e.registry.MustDefinition(name)
		if strings.TrimSpace(def.EinoSkill) == "" {
			return
		}
		if _, ok := seen[def.EinoSkill]; ok {
			return
		}
		seen[def.EinoSkill] = struct{}{}
		planned = append(planned, PlannedSkill{
			BusinessName: def.Name,
			EinoName:     def.EinoSkill,
			Role:         role,
			Description:  def.Description,
		})
	}

	for _, primary := range primaries {
		appendSkill(primary, "primary")
	}
	for _, addon := range addons {
		appendSkill(addon, "addon")
	}

	if len(planned) == 0 {
		def := e.registry.MustDefinition(NormalChatSkill)
		planned = append(planned, PlannedSkill{
			BusinessName: def.Name,
			EinoName:     def.EinoSkill,
			Role:         "primary",
			Description:  def.Description,
		})
	}

	return ExecutionPlan{
		LeadPrimary: planned[0],
		Skills:      planned,
	}
}

// buildPrimaryCompositionGuidance tells the model how to merge multiple primary
// skills into one coherent answer instead of isolated sections.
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
