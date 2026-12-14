package agent

import (
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestWebTicketResponseUsesMarkdown(t *testing.T) {
	input := []*schema.Message{schema.UserMessage("可以中转的车票")}
	web := promptMessagesForClient(input, true)[0].Content
	if !strings.Contains(web, "Markdown") || strings.Contains(web, "plan_presentation") || !strings.Contains(web, "validate_ticket_plan") {
		t.Fatal(web)
	}
	if !strings.Contains(buildPromptMessages(input)[0].Content, "plan_presentation") {
		t.Fatal("non-Web contract changed")
	}
}

func TestSelectPromptProfileUsesCheapTicketPlanner(t *testing.T) {
	profile := selectPromptProfile([]*schema.Message{
		{Role: schema.User, Content: "帮我找明天北京到上海最便宜的高铁票，可以中转"},
	})

	if profile.Name != cheapTicketProfile {
		t.Fatalf("profile.Name = %q, want %q", profile.Name, cheapTicketProfile)
	}
	if !strings.Contains(profile.Content, "validate_ticket_plan") {
		t.Fatal("cheap ticket profile should require validate_ticket_plan")
	}
	if !strings.Contains(profile.Content, "plan_presentation") {
		t.Fatal("cheap ticket profile should require structured presentation JSON")
	}
	if !strings.Contains(profile.Content, `"presentation_schema_version": "async_plan_v1"`) {
		t.Fatal("cheap ticket profile should include the async presentation schema version")
	}
	if !strings.Contains(profile.Content, "Never put tool calls") {
		t.Fatal("cheap ticket profile should keep tool status out of ticket options")
	}
	if !strings.Contains(profile.Content, "optional enhancement") {
		t.Fatal("cheap ticket profile should treat genui_tool as optional")
	}
}

func TestSelectPromptProfileUsesCheapTicketPlannerForSmartQuery(t *testing.T) {
	profile := selectPromptProfile([]*schema.Message{
		{Role: schema.User, Content: "智能查询\norigin: 北京\ndestination: 上海"},
	})

	if profile.Name != cheapTicketProfile {
		t.Fatalf("profile.Name = %q, want %q", profile.Name, cheapTicketProfile)
	}
}

func TestRenderPromptTemplateOrdersKnownSections(t *testing.T) {
	content := renderPromptTemplate("test", map[string]string{
		"final_answer_policy": "final",
		"role":                "role",
		"tool_policy":         "tools",
	})

	roleIndex := strings.Index(content, "[role]")
	toolIndex := strings.Index(content, "[tool_policy]")
	finalIndex := strings.Index(content, "[final_answer_policy]")
	if roleIndex < 0 || toolIndex < 0 || finalIndex < 0 {
		t.Fatalf("template missing sections: %q", content)
	}
	if !(roleIndex < toolIndex && toolIndex < finalIndex) {
		t.Fatalf("template sections are not ordered: %q", content)
	}
}
