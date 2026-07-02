package skill

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestBuildRuntimeSkillTemplateData(t *testing.T) {
	messages := []*schema.Message{
		schema.UserMessage("我下周末去杭州玩，帮我看看天气和穿什么"),
	}

	data := BuildRuntimeSkillTemplateData(messages)
	if data["latest_user_request"] == "" {
		t.Fatal("latest_user_request should not be empty")
	}
	if data["destination_hint"] != "杭州玩" && data["destination_hint"] != "杭州" {
		t.Fatalf("destination_hint = %q, want杭州相关提示", data["destination_hint"])
	}
	if data["travel_time_hint"] == "" || data["travel_time_hint"] == "not explicitly provided" {
		t.Fatalf("travel_time_hint = %q, want extracted time hint", data["travel_time_hint"])
	}
}

func TestBuildRuntimeSkillTemplateDataForAddonHints(t *testing.T) {
	messages := []*schema.Message{
		schema.UserMessage("我想住得离虹桥火车站近一点，明天到上海，预算每晚600元以内，最好去浦东机场也别太折腾"),
	}

	data := BuildRuntimeSkillTemplateData(messages)
	if data["station_hint"] == "not explicitly provided" {
		t.Fatalf("station_hint = %q, want station hint", data["station_hint"])
	}
	if data["airport_hint"] == "not explicitly provided" {
		t.Fatalf("airport_hint = %q, want airport hint", data["airport_hint"])
	}
	if data["budget_hint"] == "not explicitly provided" {
		t.Fatalf("budget_hint = %q, want budget hint", data["budget_hint"])
	}
	if data["price_sensitivity_hint"] == "not explicitly provided" {
		t.Fatalf("price_sensitivity_hint = %q, want price sensitivity hint", data["price_sensitivity_hint"])
	}
}

func TestRuntimeSkillTemplateContextRoundTrip(t *testing.T) {
	ctx := WithRuntimeSkillTemplateData(context.Background(), []*schema.Message{
		schema.UserMessage("明天去南京"),
	})
	data := runtimeSkillTemplateDataFromContext(ctx)
	if data["destination_hint"] == "" {
		t.Fatal("destination_hint should be present in context")
	}
}
