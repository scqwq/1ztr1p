package skill

import (
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
)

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

func NewExecutor() *Executor {
	return &Executor{registry: NewRegistry()}
}

func (e *Executor) BuildPrompt(route RouteResult) string {
	primary := e.normalizePrimary(route.PrimarySkill)
	primaryDef := e.registry.MustDefinition(primary)
	addons := e.normalizeAddons(route.Addons)

	var b strings.Builder
	b.WriteString(strings.TrimSpace(runtimeFrameworkPrompt))
	b.WriteString("\n\n")
	b.WriteString("Selected primary skill: ")
	b.WriteString(primaryDef.Name)
	b.WriteString("\n")
	b.WriteString("Primary skill description: ")
	b.WriteString(primaryDef.Description)
	b.WriteString("\n")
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

	b.WriteString("\nPrimary skill instructions:\n")
	b.WriteString(strings.TrimSpace(primaryDef.Prompt))
	b.WriteString("\n")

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

	toolStrategy := dedupeStrings(primaryDef.ToolStrategy)
	outputRequirements := dedupeStrings(primaryDef.OutputRequirements)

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

func (e *Executor) normalizePrimary(name string) string {
	if e.registry.IsValidPrimary(name) {
		return name
	}
	return NormalChatSkill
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
