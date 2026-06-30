package skill

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestRouterRouteByBackendRulesTripPlanning(t *testing.T) {
	router := NewRouter(nil, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		{Role: schema.User, Content: "帮我规划三天杭州行程，顺便看看天气和预算"},
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if result.PrimarySkill != TripPlanningSkill {
		t.Fatalf("PrimarySkill = %s, want %s", result.PrimarySkill, TripPlanningSkill)
	}
	if len(result.Addons) != 2 {
		t.Fatalf("Addons len = %d, want 2", len(result.Addons))
	}
}

func TestRouterRouteFallsBackToNormalWithoutMatch(t *testing.T) {
	router := NewRouter(nil, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		{Role: schema.User, Content: "你好呀"},
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if result.PrimarySkill != NormalChatSkill {
		t.Fatalf("PrimarySkill = %s, want %s", result.PrimarySkill, NormalChatSkill)
	}
	if result.Source != "default" {
		t.Fatalf("Source = %s, want default", result.Source)
	}
}

func TestExecutorBuildPromptIncludesPrimaryAndAddon(t *testing.T) {
	executor := NewExecutor()

	prompt := executor.BuildPrompt(RouteResult{
		PrimarySkill: HotelSelectionSkill,
		Addons:       []string{AirportDistanceAddonSkill},
		Source:       "backend_rule",
	})

	if prompt == "" {
		t.Fatal("BuildPrompt() returned empty prompt")
	}
	if !containsAll(prompt, []string{HotelSelectionSkill, AirportDistanceAddonSkill, "Tool strategy:", "Output requirements:"}) {
		t.Fatalf("BuildPrompt() missing expected sections:\n%s", prompt)
	}
}

func containsAll(content string, parts []string) bool {
	for _, part := range parts {
		if !strings.Contains(content, part) {
			return false
		}
	}
	return true
}
