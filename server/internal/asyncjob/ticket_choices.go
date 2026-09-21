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

type TicketChoices struct {
	Choices []TicketChoice `json:"choices"`
}

type TicketChoice struct {
	Dest        string          `json:"dest"`
	Arrival     string          `json:"arrival"`
	Time        string          `json:"time"`
	TrainNumber string          `json:"train_number,omitempty"`
	Seat        string          `json:"seat,omitempty"`
	Price       string          `json:"price,omitempty"`
	Duration    string          `json:"duration,omitempty"`
	Risk        string          `json:"risk,omitempty"`
	Source      string          `json:"source,omitempty"`
	Segments    []TicketSegment `json:"segments,omitempty"`
}

type TicketSegment struct {
	From        string `json:"from"`
	To          string `json:"to"`
	TrainNumber string `json:"train_number,omitempty"`
	Time        string `json:"time,omitempty"`
	Seat        string `json:"seat,omitempty"`
	Price       string `json:"price,omitempty"`
	Duration    string `json:"duration,omitempty"`
}

type TicketChoicesRepairInput struct {
	ValidationError error
	PreviousResult  string
	Attempt         int
	MaxAttempts     int
}

const ticketChoicesFailureMessage = "车票方案结构校验失败，请重试查询。"

var (
	ticketChoicesFencePattern = regexp.MustCompile("(?is)```json\\s+ticket_choices\\s*(\\{.*?\\})\\s*```")
	ticketChoiceStatusPattern = regexp.MustCompile(`(?i)(validate_ticket_plan|write_plan|search_direct_tickets|find_split_ticket_plans|genui_tool|source_status|tool_call|工具|调用|状态|数据不可用|不可用声明|无法访问|实时票源)`)
)

func BuildTicketChoices(result string) *TicketChoices {
	choices, err := ParseTicketChoices(result)
	if err != nil {
		return nil
	}
	return choices
}

func ParseTicketChoices(result string) (*TicketChoices, error) {
	raw, err := extractTicketChoicesJSON(result)
	if err != nil {
		return nil, err
	}
	var instance any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&instance); err != nil {
		return nil, err
	}
	schema, err := compileTicketChoicesSchema()
	if err != nil {
		return nil, err
	}
	if err := schema.Validate(instance); err != nil {
		return nil, err
	}

	var choices TicketChoices
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&choices); err != nil {
		return nil, err
	}
	if err := validateTicketChoices(choices); err != nil {
		return nil, err
	}
	return &choices, nil
}

func StripTicketChoicesBlocks(result string) string {
	return strings.TrimSpace(ticketChoicesFencePattern.ReplaceAllString(result, ""))
}

func BuildTicketChoicesRepairPrompt(input TicketChoicesRepairInput) string {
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
	template := "车票结构化结果没有通过后端严格校验，请修正最终输出。这是第 %d/%d 次修复机会。\n\n" +
		"校验错误：\n%s\n\n" +
		"必须遵守：\n" +
		"1. 如果上一轮已经有真实且通过 validate_ticket_plan 的候选，请只重新输出一个 fenced JSON 块，格式必须是 ```json ticket_choices。\n" +
		"2. JSON 顶层只能有 choices；每个 choice 只能包含 dest、arrival、time、train_number、seat、price、duration、risk、source、segments。\n" +
		"3. choices 至少 1 条；dest、arrival、time 必填且是非空字符串；中转方案必须提供按行程顺序排列的 segments，直达方案可省略 segments。\n" +
		"4. 每个 segment 只能包含 from、to、train_number、time、seat、price、duration；from、to 必填且是非空字符串。\n" +
		"5. 不要加入 unknown 字段，不要在 choice 或 segment 字段里写工具调用、工具状态、校验过程、source_status、数据不可用声明。\n" +
		"6. 如果没有真实且已校验候选，不要编造车票；用一句中文说明无法形成结构化方案。\n\n" +
		"正确格式示例：\n" +
		"```json ticket_choices\n" +
		"{\n" +
		"  \"choices\": [\n" +
		"    {\n" +
		"      \"dest\": \"北京南\",\n" +
		"      \"arrival\": \"上海虹桥\",\n" +
		"      \"time\": \"2026-07-10 08:20-14:10\",\n" +
		"      \"train_number\": \"G123\",\n" +
		"      \"seat\": \"二等座\",\n" +
		"      \"price\": \"698元\",\n" +
		"      \"duration\": \"5小时50分\",\n" +
		"      \"risk\": \"需复核余票\",\n" +
		"      \"source\": \"12306 MCP\",\n" +
		"      \"segments\": [\n" +
		"        {\n" +
		"          \"from\": \"北京南\",\n" +
		"          \"to\": \"南京南\",\n" +
		"          \"train_number\": \"G123\",\n" +
		"          \"time\": \"2026-07-10 08:20-12:10\",\n" +
		"          \"seat\": \"二等座\",\n" +
		"          \"price\": \"553元\",\n" +
		"          \"duration\": \"3小时50分\"\n" +
		"        },\n" +
		"        {\n" +
		"          \"from\": \"南京南\",\n" +
		"          \"to\": \"上海虹桥\",\n" +
		"          \"train_number\": \"G456\",\n" +
		"          \"time\": \"2026-07-10 13:00-14:10\",\n" +
		"          \"seat\": \"二等座\",\n" +
		"          \"price\": \"145元\",\n" +
		"          \"duration\": \"1小时10分\"\n" +
		"        }\n" +
		"      ]\n" +
		"    }\n" +
		"  ]\n" +
		"}\n" +
		"```\n\n" +
		"上一轮输出：\n%s"
	return fmt.Sprintf(template, attempt, maxAttempts, errText, previous)
}

func extractTicketChoicesJSON(result string) ([]byte, error) {
	matches := ticketChoicesFencePattern.FindAllStringSubmatch(result, -1)
	if len(matches) == 0 {
		return nil, errors.New("ticket_choices block not found")
	}
	if len(matches) > 1 {
		return nil, errors.New("multiple ticket_choices blocks found")
	}
	if len(matches[0]) < 2 {
		return nil, errors.New("ticket_choices JSON not found")
	}
	return []byte(strings.TrimSpace(matches[0][1])), nil
}

func truncateForRepairPrompt(value string, maxRunes int) string {
	value = strings.TrimSpace(value)
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes]) + "\n...[truncated]"
}

func compileTicketChoicesSchema() (*jsonschema.Schema, error) {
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
					"required":             []any{"dest", "arrival", "time"},
					"properties": map[string]any{
						"dest":         stringSchema(),
						"arrival":      stringSchema(),
						"time":         stringSchema(),
						"train_number": stringSchema(),
						"seat":         stringSchema(),
						"price":        stringSchema(),
						"duration":     stringSchema(),
						"risk":         stringSchema(),
						"source":       stringSchema(),
						"segments": map[string]any{
							"type":     "array",
							"minItems": 1,
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []any{"from", "to"},
								"properties": map[string]any{
									"from":         stringSchema(),
									"to":           stringSchema(),
									"train_number": stringSchema(),
									"time":         stringSchema(),
									"seat":         stringSchema(),
									"price":        stringSchema(),
									"duration":     stringSchema(),
								},
							},
						},
					},
				},
			},
		},
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("ticket_choices.schema.json", schemaDoc); err != nil {
		return nil, err
	}
	return compiler.Compile("ticket_choices.schema.json")
}

func stringSchema() map[string]any {
	return map[string]any{"type": "string", "minLength": 1}
}

func validateTicketChoices(choices TicketChoices) error {
	if len(choices.Choices) == 0 {
		return errors.New("choices must not be empty")
	}
	for _, choice := range choices.Choices {
		values := []string{
			choice.Dest,
			choice.Arrival,
			choice.Time,
			choice.TrainNumber,
			choice.Seat,
			choice.Price,
			choice.Duration,
			choice.Risk,
			choice.Source,
		}
		for _, segment := range choice.Segments {
			values = append(values,
				segment.From,
				segment.To,
				segment.TrainNumber,
				segment.Time,
				segment.Seat,
				segment.Price,
				segment.Duration,
			)
		}
		for _, value := range values {
			if ticketChoiceStatusPattern.MatchString(value) {
				return errors.New("ticket choice contains tool/status text")
			}
		}
	}
	return nil
}
