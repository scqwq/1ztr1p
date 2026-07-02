package skill

import (
	"strings"
	"testing"
)

func TestBuildPromptIncludesStrictJSONPolicyWhenAddonActive(t *testing.T) {
	executor := NewExecutor()

	prompt := executor.BuildPrompt(RouteResult{
		PrimarySkills: []string{NormalChatSkill},
		Addons:        []string{JSONOutputAddonSkill},
	})
	if !strings.Contains(prompt, "Strict JSON output policy:") {
		t.Fatalf("BuildPrompt() missing strict JSON section: %q", prompt)
	}
	if !strings.Contains(prompt, "json-output tool") {
		t.Fatalf("BuildPrompt() missing json-output tool instruction: %q", prompt)
	}
}
