package asyncjob

import (
	"errors"
	"strings"
	"testing"
)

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

func TestParseTicketChoicesAcceptsSegments(t *testing.T) {
	result := "摘要\n```json ticket_choices\n" + validSegmentTicketChoicesJSON() + "\n```\n"

	choices, err := ParseTicketChoices(result)
	if err != nil {
		t.Fatalf("ParseTicketChoices() error = %v", err)
	}
	choice := choices.Choices[0]
	if choice.Dest != "北京南" || choice.Arrival != "上海虹桥" {
		t.Fatalf("choice route = %+v", choice)
	}
	if len(choice.Segments) != 2 {
		t.Fatalf("segments len = %d, want 2", len(choice.Segments))
	}
	if choice.Segments[0].From != "北京南" || choice.Segments[1].To != "上海虹桥" {
		t.Fatalf("segments = %+v", choice.Segments)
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
		{
			name:   "unknown segment field",
			result: "```json ticket_choices\n{\"choices\":[{\"dest\":\"北京南\",\"arrival\":\"上海虹桥\",\"time\":\"08:00\",\"segments\":[{\"from\":\"北京南\",\"to\":\"南京南\",\"extra\":\"bad\"}]}]}\n```",
		},
		{
			name:   "blank segment from",
			result: "```json ticket_choices\n{\"choices\":[{\"dest\":\"北京南\",\"arrival\":\"上海虹桥\",\"time\":\"08:00\",\"segments\":[{\"from\":\"\",\"to\":\"南京南\"}]}]}\n```",
		},
		{
			name:   "segment tool status leakage",
			result: "```json ticket_choices\n{\"choices\":[{\"dest\":\"北京南\",\"arrival\":\"上海虹桥\",\"time\":\"08:00\",\"segments\":[{\"from\":\"北京南\",\"to\":\"validate_ticket_plan 状态通过\"}]}]}\n```",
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

func TestBuildTicketChoicesRepairPromptMentionsSegments(t *testing.T) {
	prompt := BuildTicketChoicesRepairPrompt(TicketChoicesRepairInput{
		ValidationError: errors.New("bad segment"),
		PreviousResult:  "previous",
		Attempt:         1,
		MaxAttempts:     2,
	})
	for _, want := range []string{"segments", "\"from\"", "\"to\""} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("repair prompt missing %q:\n%s", want, prompt)
		}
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

func validSegmentTicketChoicesJSON() string {
	return `{
  "choices": [{
    "dest": "北京南",
    "arrival": "上海虹桥",
    "time": "2026-07-10 08:20-14:10",
    "train_number": "G123",
    "seat": "二等座",
    "price": "698元",
    "duration": "5小时50分",
    "risk": "需复核余票",
    "source": "12306 MCP",
    "segments": [
      {
        "from": "北京南",
        "to": "南京南",
        "train_number": "G123",
        "time": "2026-07-10 08:20-12:10",
        "seat": "二等座",
        "price": "553元",
        "duration": "3小时50分"
      },
      {
        "from": "南京南",
        "to": "上海虹桥",
        "train_number": "G456",
        "time": "2026-07-10 13:00-14:10",
        "seat": "二等座",
        "price": "145元",
        "duration": "1小时10分"
      }
    ]
  }]
}`
}
