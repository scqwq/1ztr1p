package asyncjob

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

type TicketChoices struct {
	Choices []TicketChoice `json:"choices"`
}

type TicketChoice struct {
	Dest        string `json:"dest"`
	Arrival     string `json:"arrival"`
	Time        string `json:"time"`
	TrainNumber string `json:"train_number,omitempty"`
	Seat        string `json:"seat,omitempty"`
	Price       string `json:"price,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Risk        string `json:"risk,omitempty"`
	Source      string `json:"source,omitempty"`
}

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
		for _, value := range values {
			if ticketChoiceStatusPattern.MatchString(value) {
				return errors.New("ticket choice contains tool/status text")
			}
		}
	}
	return nil
}
