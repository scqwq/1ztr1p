package skill

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestDynamicSkillRouterUsesHighestScoringKnownSkill(t *testing.T) {
	router := &dynamicSkillRouter{registry: NewRegistry()}
	route, err := router.routeFromCandidates([]dynamicSkillCandidate{
		{Name: "not-a-1ztrip-skill", Score: 0.99},
		{Name: "travel-hotel-selection", Score: 0.71},
		{Name: "travel-trip-planning", Score: 0.93},
	})
	if err != nil {
		t.Fatalf("routeFromCandidates() error = %v", err)
	}
	if len(route.Skills) != 2 || route.Skills[0] != TripPlanningSkill || route.Skills[1] != HotelSelectionSkill {
		t.Fatalf("route.Skills = %#v, want trip planning then hotel selection", route.Skills)
	}
	if route.Source != "dynamic_skill_loader" || route.Confidence != 0.93 {
		t.Fatalf("route = %#v, want dynamic loader route with leading score", route)
	}
}

func TestParseDynamicSkillCandidatesReadsMCPTextResult(t *testing.T) {
	result := &mcp.CallToolResult{Content: []mcp.Content{
		mcp.TextContent{Type: "text", Text: `{"travel-ticket-query":{"name":"travel-ticket-query","score":0.91,"abs_path":"C:/skills/travel-ticket-query/SKILL.md"}}`},
	}}
	candidates, err := parseDynamicSkillCandidates(result)
	if err != nil {
		t.Fatalf("parseDynamicSkillCandidates() error = %v", err)
	}
	if len(candidates) != 1 || candidates[0].Name != "travel-ticket-query" || candidates[0].Score != 0.91 {
		t.Fatalf("candidates = %#v", candidates)
	}
}

func TestExecutorImportsSelectedSkillBeforeModelRun(t *testing.T) {
	executor := NewExecutor()
	messages, err := executor.BuildPromptMessages(context.Background(), nil, RouteResult{
		Skills: []string{TripPlanningSkill},
		Source: "dynamic_skill_loader",
	})
	if err != nil {
		t.Fatalf("BuildPromptMessages() error = %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages len = %d, want 1", len(messages))
	}
	if got := messages[0].Content; !containsAll(got, "Imported skill instructions:", "travel-trip-planning") {
		t.Fatalf("imported prompt missing selected skill: %s", got)
	}
}

func containsAll(value string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(value, part) {
			return false
		}
	}
	return true
}
