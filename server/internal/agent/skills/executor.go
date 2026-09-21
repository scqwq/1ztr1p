package skill

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
)

const runtimeFrameworkPrompt = `
You are operating inside 1zTrip's skill-driven execution framework.
Always follow the selected top-level skill as the main policy for this request.
Treat selected references inside each skill as the most relevant workflow variants for this request.
Prioritize safety, correctness, tool efficiency, and clear travel guidance.
When location-specific downstream tools need a Location ID, first use the "city-search" tool.
Before calling a tool, check conversation memory for recent equivalent tool results from the last 20 minutes and reuse them when still valid.
`

type Executor struct {
	registry Registry
}

func NewExecutor() *Executor {
	return &Executor{registry: NewRegistry()}
}

func (e *Executor) BuildPrompt(route RouteResult) string {
	skills := e.normalizeSkills(route.Skills)
	references := e.normalizeRouteReferences(route.References, skills)
	plan := e.buildExecutionPlan(skills)

	var b strings.Builder
	b.WriteString(strings.TrimSpace(runtimeFrameworkPrompt))
	b.WriteString("\n\n")
	b.WriteString("Lead skill: ")
	b.WriteString(plan.LeadPrimary.BusinessName)
	b.WriteString("\n")
	b.WriteString("Lead skill description: ")
	b.WriteString(plan.LeadPrimary.Description)
	b.WriteString("\n")
	if len(plan.Skills) > 0 {
		b.WriteString("Imported skill loading order:\n")
		for index, planned := range plan.Skills {
			b.WriteString(fmt.Sprintf("%d. ", index+1))
			b.WriteString(planned.EinoName)
			b.WriteString(" <- ")
			b.WriteString(planned.BusinessName)
			b.WriteString("\n")
		}
	}
	if len(skills) > 1 {
		b.WriteString("Active business skill stack:\n")
		for _, skillName := range skills {
			def := e.registry.MustDefinition(skillName)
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
	if route.NeedFollowup {
		b.WriteString("The router suggests a follow-up question may be needed before a detailed answer.\n")
	}

	b.WriteString("\nSkill execution policy:\n")
	b.WriteString("- The selected skill content is already imported below; follow it before drafting the final answer.\n")
	b.WriteString("- Within a loaded skill, prioritize the selected reference playbooks for this request.\n")
	b.WriteString("- Do not dump raw skill content back to the user; absorb it and answer naturally.\n")
	b.WriteString("- If a loaded skill conflicts with the current request, explain the conflict and resolve it conservatively.\n")

	composition := e.buildSkillCompositionGuidance(skills)
	if composition != "" {
		b.WriteString("\nSkill composition guidance:\n")
		b.WriteString(composition)
		b.WriteString("\n")
	}

	if len(references) > 0 {
		b.WriteString("\nSelected references by skill:\n")
		for _, skillName := range skills {
			selected := references[skillName]
			if len(selected) == 0 {
				continue
			}
			b.WriteString("- ")
			b.WriteString(skillName)
			b.WriteString(": ")
			parts := make([]string, 0, len(selected))
			for _, referenceName := range selected {
				reference, ok := e.registry.Reference(skillName, referenceName)
				if !ok {
					continue
				}
				parts = append(parts, reference.Name+" ("+reference.Description+")")
			}
			b.WriteString(strings.Join(parts, "; "))
			b.WriteString("\n")
		}
	}

	return strings.TrimSpace(b.String())
}

func (e *Executor) BuildPromptMessages(ctx context.Context, messages []*schema.Message, route RouteResult) ([]*schema.Message, error) {
	importedSkills, err := e.importSelectedSkills(ctx, route)
	if err != nil {
		return nil, err
	}
	content := e.BuildPrompt(route)
	if importedSkills != "" {
		content += "\n\nImported skill instructions:\n\n" + importedSkills
	}
	systemMessage := &schema.Message{
		Role:    schema.System,
		Content: content,
	}

	out := make([]*schema.Message, 0, len(messages)+1)
	out = append(out, systemMessage)
	out = append(out, messages...)
	return out, nil
}

func (e *Executor) importSelectedSkills(ctx context.Context, route RouteResult) (string, error) {
	backend, err := NewEinoBackend()
	if err != nil {
		return "", fmt.Errorf("create embedded skill backend: %w", err)
	}
	plan := e.buildExecutionPlan(e.normalizeSkills(route.Skills))
	blocks := make([]string, 0, len(plan.Skills))
	for _, planned := range plan.Skills {
		loaded, err := backend.Get(ctx, planned.EinoName)
		if err != nil {
			return "", fmt.Errorf("import skill %s: %w", planned.EinoName, err)
		}
		content, err := buildEmbeddedSkillResult(ctx, loaded, "")
		if err != nil {
			return "", fmt.Errorf("build imported skill %s: %w", planned.EinoName, err)
		}
		blocks = append(blocks, content)
	}
	return strings.TrimSpace(strings.Join(blocks, "\n\n")), nil
}

func (e *Executor) normalizeSkills(names []string) []string {
	if len(names) == 0 {
		return []string{NormalChatSkill}
	}
	out := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if !e.registry.IsValidSkill(name) {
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

func (e *Executor) normalizeRouteReferences(references map[string][]string, skills []string) map[string][]string {
	if len(references) == 0 || len(skills) == 0 {
		return nil
	}
	out := make(map[string][]string, len(references))
	for _, skillName := range skills {
		selected := references[skillName]
		if len(selected) == 0 {
			continue
		}
		items := make([]string, 0, len(selected))
		seen := make(map[string]struct{}, len(selected))
		for _, referenceName := range selected {
			if !e.registry.IsValidReference(skillName, referenceName) {
				continue
			}
			if _, ok := seen[referenceName]; ok {
				continue
			}
			seen[referenceName] = struct{}{}
			items = append(items, referenceName)
		}
		if len(items) > 0 {
			out[skillName] = items
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (e *Executor) buildExecutionPlan(skills []string) ExecutionPlan {
	planned := make([]PlannedSkill, 0, len(skills))
	seen := make(map[string]struct{}, len(skills))

	for _, skillName := range skills {
		def := e.registry.MustDefinition(skillName)
		if strings.TrimSpace(def.EinoSkill) == "" {
			continue
		}
		if _, ok := seen[def.EinoSkill]; ok {
			continue
		}
		seen[def.EinoSkill] = struct{}{}
		planned = append(planned, PlannedSkill{
			BusinessName: def.Name,
			EinoName:     def.EinoSkill,
			Description:  def.Description,
		})
	}

	if len(planned) == 0 {
		def := e.registry.MustDefinition(NormalChatSkill)
		planned = append(planned, PlannedSkill{
			BusinessName: def.Name,
			EinoName:     def.EinoSkill,
			Description:  def.Description,
		})
	}

	return ExecutionPlan{
		LeadPrimary: planned[0],
		Skills:      planned,
	}
}

func (e *Executor) buildSkillCompositionGuidance(skills []string) string {
	if len(skills) <= 1 {
		return ""
	}

	has := func(name string) bool {
		for _, skillName := range skills {
			if skillName == name {
				return true
			}
		}
		return false
	}

	lines := []string{
		"Treat the first selected skill as the lead workflow and the remaining selected skills as co-objectives that must be satisfied in the same answer.",
		"Do not answer each skill in isolation; synthesize one coherent travel recommendation.",
	}

	switch {
	case has(TicketQuerySkill) && has(TripPlanningSkill) && has(HotelSelectionSkill):
		lines = append(lines,
			"Use ticket-query as the concrete transport search layer, trip-planning as the trip-flow layer, and hotel-selection as the overnight or area-selection layer.",
			"When a route includes an intermediate stop or overnight stay, make the ticket and hotel advice explicitly support each other.",
		)
	case has(TicketQuerySkill) && has(HotelSelectionSkill):
		lines = append(lines,
			"When ticket choices change the best station-side or airport-side lodging area, explain that relationship explicitly instead of recommending tickets and hotels separately.",
		)
	case has(TicketQuerySkill) && has(TripPlanningSkill):
		lines = append(lines,
			"Use ticket-query to produce concrete route candidates, then let trip-planning explain how those candidates shape the larger itinerary rhythm.",
		)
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
			"When skills overlap, resolve them in the order listed and explicitly call out any trade-offs between them.",
		)
	}

	return strings.Join(lines, "\n")
}
