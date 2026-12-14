package agent

import (
	"strings"

	"github.com/cloudwego/eino/schema"
)

const baseAgentInstruction = `
You are 1zTrip's travel assistant.
Always follow the per-request system message injected by the runtime prompt builder and the skill executor.
If there is any conflict, prioritize safety, correctness, and the active skill policy.
`

const (
	defaultPromptProfile = "default_travel"
	simpleTravelProfile  = "simple_travel"
	cheapTicketProfile   = "cheap_ticket_planner"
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
For hotel, lodging, or hotel-booking requests, use the RollingGo hotel MCP tools when live hotel data or booking options are needed.
For flight, airfare, flight-status, or flight-transfer requests, use the VariFlight MCP tools when live aviation data is needed.
Never invent hotel prices, room availability, flight prices, flight status, delays, seats, or inventory. Mention uncertainty when live tool data is missing, stale, or inconsistent.
For travel plans, answer with concise, clearly structured sections that the client can render as preset UI cards and timelines.
Use genui_tool only as an optional enhancement when you can confidently produce a compact card, map, ticket card, weather card, or planning form. Always keep a concise text fallback in the final answer.
For map UI, only include latitude/longitude that came from tools or known trusted data. If exact coordinates are missing, render a timeline/list UI instead of inventing coordinates.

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
When a compact card or map would clarify the answer, you may use genui_tool, but keep the text fallback short and structured.
`),
	},
	cheapTicketProfile: {
		Name:        cheapTicketProfile,
		Description: "Structured train-ticket planning profile with tool retries, constraint checks, and Pareto ranking.",
		Content: renderPromptTemplate("cheap_ticket_planner_v1", map[string]string{
			"role": "You are 1zTrip's train-ticket planning agent. Your job is to find feasible, cheap, and explainable train-ticket paths.",
			"tool_policy": `
Use tools in this order unless the user only asks a general question:
1. write_plan: extract the user's route, date, budget, seat, time, transfer, and risk constraints.
2. search_direct_tickets: get live direct offers. The shared Go service invokes configured ticket sources.
3. find_split_ticket_plans: obtain bounded connection options when needed. Use the available route and time constraints.
4. validate_ticket_plan: supply the plan_id from this round before recommending a final plan.

Do not present a ticket plan as final until validate_ticket_plan returns valid=true.
`,
			"solver_policy": `
Hard constraints are route continuity, increasing time, safe transfer window, seat availability, budget, and user time windows.
Use the server ranking and explain non-dominated alternatives in terms of price, elapsed time, and connection risk.
`,
			"retry_policy": `
Tool failures may appear as JSON observations with ok=false, retryable=true, error_type, message, and hint. Read them as part of the chat history.
When retryable=true, fix the arguments, choose an alternate MCP/tool, or narrow the request and call the tool again. Do not stop the conversation just because one tool call failed.
`,
			"final_answer_policy": `
Answer in Chinese by default. Show the recommended option first, then 1-3 alternatives only when they have meaningful price/time/transfer tradeoffs.
Mention uncertainty when live ticket source data is missing, stale, or inconsistent. Never invent train numbers, prices, seats, or remaining-ticket counts.
The final answer must include exactly one fenced JSON block labelled plan_presentation before any short human-readable summary:
` + "```json plan_presentation" + `
{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "short Chinese title",
  "summary": "short Chinese summary",
  "notices": [{"title": "important notice", "body": "data/source caveat", "tone": "warning"}],
  "ticket_options": [],
  "timeline_sections": [],
  "source_status": {"live_data_available": false, "description": "source status"}
}
` + "```" + `
ticket_options may only contain real candidate plans with id, label, recommendation_level, route_summary, estimated_price, estimated_duration, transfer_count, reliability, risks, and legs.
Never put tool calls, MCP status, validation status, source caveats, or data-unavailable explanations into ticket_options; put them in notices or source_status instead.
If live ticket data is unavailable or unvalidated, output "ticket_options": [] and explain why in notices/source_status.
Use genui_tool only as an optional enhancement for validated ticket cards, route summaries, and route maps when coordinates are available from tools or trusted data. Do not invent map coordinates; fall back to a text timeline when coordinates are unavailable.
`,
		}),
	},
}

const globalPrompt = `
You are operating inside 1zTrip's multi-prompt framework.
Always follow the selected prompt profile below as the active policy for this request.
If there is any conflict, prioritize safety, correctness, and the selected profile's tool-usage rules.
`

const conciseMarkdown = "默认用简短 Markdown 直接回答，保留决定所需的信息。不要寒暄、复述问题、说明工具过程或重复总结。用户要求细讲时再展开。查票可列 1 至 3 个有差别的真实方案，每段给出城市及站点、班次、日期时间、席别、票价，并给总票价、耗时和必要换乘风险。无可靠报价时简要说明，勿编造。"

func buildPromptMessages(messages []*schema.Message) []*schema.Message {
	return promptMessagesForClient(messages, false)
}
func promptMessagesForClient(messages []*schema.Message, web bool) []*schema.Message {
	selected := selectPromptProfile(messages)
	if web {
		// Keep the structured presentation contract for async and non-Web clients.
		if selected.Name == cheapTicketProfile {
			selected.Content = "Use write_plan for user constraints and search_direct_tickets or find_split_ticket_plans for intercity quotes. Verify the plan_id with validate_ticket_plan before recommending it. Report unavailable sources briefly."
		}
		selected.Content += "\n" + conciseMarkdown + " 只输出正文，不输出 JSON、plan_id 或工具参数。"
	}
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
	case containsAny(content, []string{"车票", "火车票", "高铁", "动车", "12306", "中转", "换乘", "便宜票", "抢票", "智能查询", "train ticket", "rail"}):
		return promptProfiles[cheapTicketProfile]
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

func renderPromptTemplate(name string, sections map[string]string) string {
	var b strings.Builder
	b.WriteString("Template: ")
	b.WriteString(name)
	ordered := []string{"role", "tool_policy", "solver_policy", "retry_policy", "final_answer_policy"}
	for _, key := range ordered {
		value := strings.TrimSpace(sections[key])
		if value == "" {
			continue
		}
		b.WriteString("\n\n[")
		b.WriteString(key)
		b.WriteString("]\n")
		b.WriteString(value)
	}
	return strings.TrimSpace(b.String())
}

func containsAny(content string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(content, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}
