package asyncjob

import "testing"

func TestParseTripChoicesAcceptsValidJSON(t *testing.T) {
	result := "摘要\n```json trip_choices\n" + validTripChoicesJSON() + "\n```\n"
	choices, err := ParseTripChoices(result)
	if err != nil {
		t.Fatalf("ParseTripChoices() error = %v", err)
	}
	if len(choices.Choices) != 1 || choices.Choices[0].Place != "星海广场" {
		t.Fatalf("choices = %+v", choices)
	}
	if stripped := StripTripChoicesBlocks(result); stripped == result || stripped == "" {
		t.Fatalf("StripTripChoicesBlocks() = %q", stripped)
	}
}

func TestParseTripChoicesRejectsInvalidShapes(t *testing.T) {
	tests := []struct {
		name   string
		result string
	}{
		{
			name:   "missing fence",
			result: validTripChoicesJSON(),
		},
		{
			name:   "invalid json",
			result: "```json trip_choices\n{\"choices\":[}\n```",
		},
		{
			name:   "multiple blocks",
			result: "```json trip_choices\n" + validTripChoicesJSON() + "\n```\n```json trip_choices\n" + validTripChoicesJSON() + "\n```",
		},
		{
			name:   "unknown field",
			result: "```json trip_choices\n{\"choices\":[{\"place\":\"星海广场\",\"index\":1,\"category\":\"地标\",\"time\":\"上午\",\"duration\":\"2小时\",\"extra\":\"bad\"}]}\n```",
		},
		{
			name:   "empty choices",
			result: "```json trip_choices\n{\"choices\":[]}\n```",
		},
		{
			name:   "tool status text",
			result: "```json trip_choices\n{\"choices\":[{\"place\":\"星海广场\",\"index\":1,\"category\":\"工具调用状态\",\"time\":\"上午\",\"duration\":\"2小时\"}]}\n```",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseTripChoices(tt.result); err == nil {
				t.Fatal("ParseTripChoices() error = nil, want error")
			}
		})
	}
}

func validTripChoicesJSON() string {
	return `{
  "choices": [
    {
      "place": "星海广场",
      "index": 1,
      "category": "城市地标",
      "time": "第 1 天 上午",
      "duration": "2 小时"
    }
  ]
}`
}
