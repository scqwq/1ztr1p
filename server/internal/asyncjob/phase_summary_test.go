package asyncjob

import (
	"strings"
	"testing"
)

func TestParsePhaseSummaryResult(t *testing.T) {
	title, summary, err := ParsePhaseSummaryResult(`{"title":"理解需求","summary":"已识别目的地、日期和轻松游偏好。"}`)
	if err != nil {
		t.Fatalf("ParsePhaseSummaryResult() error = %v", err)
	}
	if title != "理解需求" || summary != "已识别目的地、日期和轻松游偏好。" {
		t.Fatalf("parsed title=%q summary=%q", title, summary)
	}
}

func TestParsePhaseSummaryResultAcceptsFencedJSON(t *testing.T) {
	_, summary, err := ParsePhaseSummaryResult("```json\n{\"title\":\"工具结果\",\"summary\":\"已拿到地点观察，等待组合路线。\"}\n```")
	if err != nil {
		t.Fatalf("ParsePhaseSummaryResult() error = %v", err)
	}
	if summary != "已拿到地点观察，等待组合路线。" {
		t.Fatalf("summary = %q", summary)
	}
}

func TestParsePhaseSummaryResultRejectsInvalidPayload(t *testing.T) {
	tests := []string{
		`not json`,
		`{"title":"","summary":"内容"}`,
		`{"title":"标题","summary":""}`,
		`{"title":"标题","summary":"内容","extra":true}`,
	}
	for _, input := range tests {
		if _, _, err := ParsePhaseSummaryResult(input); err == nil {
			t.Fatalf("ParsePhaseSummaryResult(%q) expected error", input)
		}
	}
}

func TestParsePhaseSummaryResultTruncatesLongText(t *testing.T) {
	longTitle := strings.Repeat("题", phaseSummaryMaxTitleRunes+4)
	longSummary := strings.Repeat("摘", phaseSummaryMaxSummaryRunes+8)
	title, summary, err := ParsePhaseSummaryResult(`{"title":"` + longTitle + `","summary":"` + longSummary + `"}`)
	if err != nil {
		t.Fatalf("ParsePhaseSummaryResult() error = %v", err)
	}
	if len([]rune(title)) != phaseSummaryMaxTitleRunes {
		t.Fatalf("title runes = %d", len([]rune(title)))
	}
	if len([]rune(summary)) != phaseSummaryMaxSummaryRunes {
		t.Fatalf("summary runes = %d", len([]rune(summary)))
	}
}
