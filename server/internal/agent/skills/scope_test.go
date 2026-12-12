package skill

import (
	"context"
	"github.com/cloudwego/eino/schema"
	"slices"
	"strings"
	"testing"
)

type scopeResolver struct{ names []string }

func (s scopeResolver) Route(context.Context, string) (RouteResult, error) {
	return RouteResult{Skills: s.names, References: map[string][]string{TicketQuerySkill: {"value-ticket-routing"}}}, nil
}
func (scopeResolver) Close() error { return nil }
func TestRestrictedDynamicAndFallback(t *testing.T) {
	for _, role := range [][3]string{{TripPlanningSkill, HotelSelectionSkill, TicketQuerySkill}, {TransportCompareSkill, TicketQuerySkill, HotelSelectionSkill}} {
		for _, input := range [][]string{{role[2], role[1]}, {role[2]}, nil} {
			router := NewRouter(nil, nil, scopeResolver{input}).Restricted(role[0], role[1])
			out, err := router.Route(context.Background(), []*schema.Message{schema.UserMessage("test")})
			if err != nil || len(out.Skills) != 1 || !slices.Contains(role[:2], out.Skills[0]) || len(out.References[role[2]]) > 0 {
				t.Fatalf("out-of-scope skill: %+v, %v", out, err)
			}
			if strings.Contains(router.skillRouterPrompt(), role[2]) || len(router.normalizeSkills([]string{role[2]})) != 0 {
				t.Fatal("LLM routing includes forbidden skill")
			}
		}
	}
}
