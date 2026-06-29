package agent

import (
	"strings"
	"testing"
)

func TestStripA2UIJSONBlocks(t *testing.T) {
	input := strings.Join([]string{
		"Here is your ticket.",
		"",
		"```json",
		`{"version":"v0.9","createSurface":{"surfaceId":"ticket","catalogId":"com.1ztrip.travel_catalog"}}`,
		"```",
		"",
		"```json",
		`{"version":"v0.9","updateComponents":{"surfaceId":"ticket","components":[{"id":"root","component":"TicketCard"}]}}`,
		"```",
		"",
		"Use 12306 for final confirmation.",
	}, "\n")

	got := stripA2UIJSONBlocks(input)
	want := strings.Join([]string{
		"Here is your ticket.",
		"",
		"Use 12306 for final confirmation.",
	}, "\n")

	if got != want {
		t.Fatalf("stripA2UIJSONBlocks() = %q, want %q", got, want)
	}
}

func TestStripA2UIJSONBlocksKeepsNormalCode(t *testing.T) {
	input := strings.Join([]string{
		"Normal response.",
		"",
		"```json",
		`{"city":"Dalian","weather":"sunny"}`,
		"```",
	}, "\n")

	got := stripA2UIJSONBlocks(input)
	if got != input {
		t.Fatalf("stripA2UIJSONBlocks() changed normal JSON: %q", got)
	}
}
