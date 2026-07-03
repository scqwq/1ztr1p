package asyncjob

import "testing"

func TestParseTicketChoicesAcceptsValidJSON(t *testing.T) {
	result := "摘要\n```json ticket_choices\n" + validTicketChoicesJSON() + "\n```\n"

	choices, err := ParseTicketChoices(result)
	if err != nil {
		t.Fatalf("ParseTicketChoices() error = %v", err)
	}
	if len(choices.Choices) != 1 {
		t.Fatalf("choices len = %d, want 1", len(choices.Choices))
	}
	if choices.Choices[0].Dest != "北京南" || choices.Choices[0].Arrival != "南京南" {
		t.Fatalf("choice route = %+v", choices.Choices[0])
	}
	if stripped := StripTicketChoicesBlocks(result); stripped == result || stripped == "" {
		t.Fatalf("strip result = %q", stripped)
	}
}

func TestParseTicketChoicesRejectsInvalidShapes(t *testing.T) {
	tests := []struct {
		name   string
		result string
	}{
		{
			name:   "malformed JSON",
			result: "```json ticket_choices\n{\"choices\":[}\n```",
		},
		{
			name:   "duplicate blocks",
			result: "```json ticket_choices\n" + validTicketChoicesJSON() + "\n```\n```json ticket_choices\n" + validTicketChoicesJSON() + "\n```",
		},
		{
			name:   "unknown field",
			result: "```json ticket_choices\n{\"choices\":[{\"dest\":\"北京南\",\"arrival\":\"南京南\",\"time\":\"08:00\",\"extra\":\"bad\"}]}\n```",
		},
		{
			name:   "empty choices",
			result: "```json ticket_choices\n{\"choices\":[]}\n```",
		},
		{
			name:   "tool status leakage",
			result: "```json ticket_choices\n{\"choices\":[{\"dest\":\"北京南\",\"arrival\":\"南京南\",\"time\":\"08:00\",\"risk\":\"validate_ticket_plan 状态通过\"}]}\n```",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseTicketChoices(tt.result); err == nil {
				t.Fatal("ParseTicketChoices() error = nil, want error")
			}
		})
	}
}

func validTicketChoicesJSON() string {
	return `{
  "choices": [{
    "dest": "北京南",
    "arrival": "南京南",
    "time": "2026-07-10 08:20-12:10",
    "train_number": "G123",
    "seat": "二等座",
    "price": "553元",
    "duration": "3小时50分",
    "risk": "需复核余票",
    "source": "12306 MCP"
  }]
}`
}
