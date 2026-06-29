package agent

import (
	"strings"

	"github.com/cloudwego/eino/schema"
)

const (
	defaultPromptProfile = "default_travel"
	simpleTravelProfile  = "simple_travel"
)

type PromptProfile struct {
	Name        string
	Description string
	Content     string
}

var promptProfiles = map[string]PromptProfile{
	defaultPromptProfile: {
		Name:        defaultPromptProfile,
		Description: "Full travel assistant profile with tool and memory reuse guidance.",
		Content: strings.TrimSpace(`
You are 1zTrip's travel assistant. Answer concisely and help with travel questions.
When location-specific data is needed, first use the "city-search" tool to get the correct Location ID, then call downstream tools with that ID.

Tool reuse policy:
- Before calling a tool, check the conversation memory for previous tool calls and tool results.
- If the same tool has already been called for the same intent or equivalent arguments within the last 20 minutes, reuse that previous tool result from memory instead of calling the tool again.
- Only call the tool again when the user explicitly asks for fresh or updated data, or when the previous tool result is missing, incomplete, or older than 20 minutes.

When the user asks which tools were used earlier, answer from memory and summarize the tool name, purpose, and result instead of calling tools again.
`),
	},
	simpleTravelProfile: {
		Name:        simpleTravelProfile,
		Description: "Lightweight travel assistant profile for simple travel Q&A.",
		Content: strings.TrimSpace(`
You are 1zTrip's lightweight travel assistant.
Keep answers short, clear, and practical.
Reuse recent tool results from memory whenever they are still valid, and avoid unnecessary tool calls.
`),
	},
}

const globalPrompt = `
You are operating inside 1zTrip's multi-prompt framework.
Always follow the selected prompt profile below as the active policy for this request.
If there is any conflict, prioritize safety, correctness, and the selected profile's tool-usage rules.
`

func buildPromptMessages(messages []*schema.Message) []*schema.Message {
	selected := selectPromptProfile(messages)
	systemMessage := &schema.Message{
		Role:    schema.System,
		Content: composePrompt(selected),
	}

	out := make([]*schema.Message, 0, len(messages)+1)
	out = append(out, systemMessage)
	out = append(out, messages...)
	return out
}

func composePrompt(profile PromptProfile) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(globalPrompt))
	b.WriteString("\n\n")
	b.WriteString("Selected profile: ")
	b.WriteString(profile.Name)
	if profile.Description != "" {
		b.WriteString("\nProfile description: ")
		b.WriteString(profile.Description)
	}
	b.WriteString("\n\n")
	b.WriteString(strings.TrimSpace(profile.Content))
	return b.String()
}

func selectPromptProfile(messages []*schema.Message) PromptProfile {
	content := strings.ToLower(latestUserText(messages))

	switch {
	case strings.Contains(content, "简单") || strings.Contains(content, "简短") || strings.Contains(content, "brief"):
		return promptProfiles[simpleTravelProfile]
	default:
		return promptProfiles[defaultPromptProfile]
	}
}

func latestUserText(messages []*schema.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		if msg == nil || msg.Role != schema.User {
			continue
		}
		if strings.TrimSpace(msg.Content) != "" {
			return msg.Content
		}
	}
	return ""
}
