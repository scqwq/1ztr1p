package skill

import (
	"context"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/cloudwego/eino/schema"
)

func TestRouteForcesJSONOutputAddonWhenKeywordMatches(t *testing.T) {
	router := NewRouter(nil, config.AgentConfig{JSONOutputTriggerKeyword: "#json"}, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		schema.UserMessage("请用 #json 返回这次建议"),
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if len(result.Addons) != 1 || result.Addons[0] != JSONOutputAddonSkill {
		t.Fatalf("Route() addons = %#v, want [%q]", result.Addons, JSONOutputAddonSkill)
	}
	if !strings.Contains(result.Reason, "json output trigger keyword matched") {
		t.Fatalf("Route() reason = %q, want trigger note", result.Reason)
	}
}

func TestRouteDoesNotForceJSONOutputAddonWithoutKeywordMatch(t *testing.T) {
	router := NewRouter(nil, config.AgentConfig{JSONOutputTriggerKeyword: "#json"}, nil)

	result, err := router.Route(context.Background(), []*schema.Message{
		schema.UserMessage("给我普通文字建议就行"),
	})
	if err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if len(result.Addons) != 0 {
		t.Fatalf("Route() addons = %#v, want none", result.Addons)
	}
}
