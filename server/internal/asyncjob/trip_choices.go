package asyncjob

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

type TripChoices struct {
	Choices []TripChoice `json:"choices"`
}

type TripChoice struct {
	Place    string `json:"place"`
	Index    int    `json:"index"`
	Category string `json:"category"`
	Time     string `json:"time"`
	Duration string `json:"duration"`
}

type TripChoicesRepairInput struct {
	ValidationError error
	PreviousResult  string
	Attempt         int
	MaxAttempts     int
}

const tripChoicesFailureMessage = "旅行规划结构校验失败，请重试规划。"

var (
	tripChoicesFencePattern = regexp.MustCompile("(?is)```json\\s+trip_choices\\s*(\\{.*?\\})\\s*```")
	tripChoiceStatusPattern = regexp.MustCompile(`(?i)(mcp|tool|validate_ticket_plan|write_plan|search_direct_tickets|find_split_ticket_plans|genui_tool|source_status|tool_call|工具|调用|状态|数据不可用|不可用声明|无法访问|实时票源)`)
)

func BuildTripChoices(result string) *TripChoices {
	choices, err := ParseTripChoices(result)
	if err != nil {
		return nil
	}
	return choices
}

func ParseTripChoices(result string) (*TripChoices, error) {
	raw, err := extractTripChoicesJSON(result)
	if err != nil {
		return nil, err
	}
	var instance any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&instance); err != nil {
		return nil, err
	}
	schema, err := compileTripChoicesSchema()
	if err != nil {
		return nil, err
	}
	if err := schema.Validate(instance); err != nil {
		return nil, err
	}

	var choices TripChoices
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&choices); err != nil {
		return nil, err
	}
	if err := validateTripChoices(choices); err != nil {
		return nil, err
	}
	return &choices, nil
}

func StripTripChoicesBlocks(result string) string {
	return strings.TrimSpace(tripChoicesFencePattern.ReplaceAllString(result, ""))
}

func BuildTripChoicesRepairPrompt(input TripChoicesRepairInput) string {
	attempt := input.Attempt
	if attempt < 1 {
		attempt = 1
	}
	maxAttempts := input.MaxAttempts
	if maxAttempts < attempt {
		maxAttempts = attempt
	}
	errText := "unknown validation error"
	if input.ValidationError != nil {
		errText = input.ValidationError.Error()
	}
	previous := truncateForRepairPrompt(input.PreviousResult, 4000)
	template := "旅行规划结构化结果没有通过后端严格校验，请修正最终输出。这是第 %d/%d 次修复机会。\n\n" +
		"校验错误：\n%s\n\n" +
		"必须遵守：\n" +
		"1. 如果上一轮已经有真实、可展示的地点或路线节点，请只重新输出一个 fenced JSON 块，格式必须是 ```json trip_choices。\n" +
		"2. JSON 顶层只能有 choices；每个 choice 只能包含 place、index、category、time、duration。\n" +
		"3. choices 至少 1 条；place、index、category、time、duration 都必填，index 必须是正整数。\n" +
		"4. 不要加入 unknown 字段，不要在 choice 字段里写工具调用、工具状态、校验过程、source_status、数据不可用声明。\n" +
		"5. 如果没有真实可用内容，不要编造地点；用一句中文说明无法形成结构化方案。\n\n" +
		"正确格式示例：\n" +
		"```json trip_choices\n" +
		"{\n" +
		"  \"choices\": [\n" +
		"    {\n" +
		"      \"place\": \"星海广场\",\n" +
		"      \"index\": 1,\n" +
		"      \"category\": \"城市地标\",\n" +
		"      \"time\": \"第 1 天 上午\",\n" +
		"      \"duration\": \"2 小时\"\n" +
		"    }\n" +
		"  ]\n" +
		"}\n" +
		"```\n\n" +
		"上一轮输出：\n%s"
	return fmt.Sprintf(template, attempt, maxAttempts, errText, previous)
}

func extractTripChoicesJSON(result string) ([]byte, error) {
	matches := tripChoicesFencePattern.FindAllStringSubmatch(result, -1)
	if len(matches) == 0 {
		return nil, errors.New("trip_choices block not found")
	}
	if len(matches) > 1 {
		return nil, errors.New("multiple trip_choices blocks found")
	}
	if len(matches[0]) < 2 {
		return nil, errors.New("trip_choices JSON not found")
	}
	return []byte(strings.TrimSpace(matches[0][1])), nil
}

func compileTripChoicesSchema() (*jsonschema.Schema, error) {
	schemaDoc := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"choices"},
		"properties": map[string]any{
			"choices": map[string]any{
				"type":     "array",
				"minItems": 1,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []any{"place", "index", "category", "time", "duration"},
					"properties": map[string]any{
						"place":    stringSchema(),
						"index":    map[string]any{"type": "integer", "minimum": 1},
						"category": stringSchema(),
						"time":     stringSchema(),
						"duration": stringSchema(),
					},
				},
			},
		},
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("trip_choices.schema.json", schemaDoc); err != nil {
		return nil, err
	}
	return compiler.Compile("trip_choices.schema.json")
}

func validateTripChoices(choices TripChoices) error {
	if len(choices.Choices) == 0 {
		return errors.New("choices must not be empty")
	}
	for _, choice := range choices.Choices {
		values := []string{
			choice.Place,
			choice.Category,
			choice.Time,
			choice.Duration,
		}
		for _, value := range values {
			if tripChoiceStatusPattern.MatchString(value) {
				return errors.New("trip choice contains tool/status text")
			}
		}
	}
	return nil
}
