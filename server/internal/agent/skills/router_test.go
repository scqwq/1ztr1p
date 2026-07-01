package skill

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type fakeChatModel struct {
	primaryResponse string
	addonResponse   string
	mu              sync.Mutex
}

func (f *fakeChatModel) Generate(_ context.Context, input []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	systemPrompt := ""
	if len(input) > 0 && input[0] != nil {
		systemPrompt = input[0].Content
	}
	switch {
	case strings.Contains(systemPrompt, "travel primary-skill router"):
		return schema.AssistantMessage(f.primaryResponse, nil), nil
	case strings.Contains(systemPrompt, "addon-skill router"):
		return schema.AssistantMessage(f.addonResponse, nil), nil
	default:
		return schema.AssistantMessage("", nil), nil
	}
}

func (f *fakeChatModel) Stream(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, nil
}

func TestRouterRouteByLLMSelectsMultiplePrimariesAndAddons(t *testing.T) {
	router := NewRouter(&fakeChatModel{
		primaryResponse: `{"primary_skills":["transport_compare_skill","hotel_selection_skill"],"confidence":0.9,"need_followup":false,"reason":"the user wants both tickets and hotels"}`,
		addonResponse:   `{"addons":["budget_control_addon","station_distance_addon"],"confidence":0.8,"reason":"budget and station access matter"}`,
	}, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		{Role: schema.User, Content: "帮我看看车票和酒店，预算省一点，最好离高铁站方便"},
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if !containsAll(result.PrimarySkills, []string{TransportCompareSkill, HotelSelectionSkill}) {
		t.Fatalf("PrimarySkills = %v, want transport + hotel", result.PrimarySkills)
	}
	if !containsAll(result.Addons, []string{BudgetControlAddonSkill, StationDistanceAddonSkill}) {
		t.Fatalf("Addons = %v, want budget + station", result.Addons)
	}
	if result.Source != "llm_parallel_router" {
		t.Fatalf("Source = %s, want llm_parallel_router", result.Source)
	}
}

func TestRouterRouteFallsBackToNormalWithoutModel(t *testing.T) {
	router := NewRouter(nil, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		{Role: schema.User, Content: "你好呀"},
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if !containsAll(result.PrimarySkills, []string{NormalChatSkill}) {
		t.Fatalf("PrimarySkills = %v, want [%s]", result.PrimarySkills, NormalChatSkill)
	}
	if result.Source != "default" {
		t.Fatalf("Source = %s, want default", result.Source)
	}
}

func TestExecutorBuildPromptIncludesPrimaryAndAddon(t *testing.T) {
	executor := NewExecutor()

	prompt := executor.BuildPrompt(RouteResult{
		PrimarySkills: []string{TransportCompareSkill, HotelSelectionSkill},
		Addons:        []string{AirportDistanceAddonSkill},
		Source:        "llm_parallel_router",
	})

	if prompt == "" {
		t.Fatal("BuildPrompt() returned empty prompt")
	}
	if !containsAllString(prompt, []string{"travel-transport-compare", "travel-hotel-selection", "travel-airport-distance", "Recommended Eino skill loading order:", "Primary composition guidance:", "Skill execution policy:"}) {
		t.Fatalf("BuildPrompt() missing expected sections:\n%s", prompt)
	}
}

func containsAll(items []string, expected []string) bool {
	for _, part := range expected {
		found := false
		for _, item := range items {
			if item == part {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func containsAllString(content string, parts []string) bool {
	for _, part := range parts {
		if !strings.Contains(content, part) {
			return false
		}
	}
	return true
}
