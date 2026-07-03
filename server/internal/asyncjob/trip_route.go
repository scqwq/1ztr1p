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

type TripRoute struct {
	Destination  string                 `json:"destination"`
	Title        string                 `json:"title"`
	Summary      string                 `json:"summary"`
	Days         []TripRouteDay         `json:"days"`
	SourceStatus *TripRouteSourceStatus `json:"source_status,omitempty"`
}

type TripRouteDay struct {
	Date     string             `json:"date"`
	Label    string             `json:"label"`
	Theme    string             `json:"theme"`
	Stops    []TripRouteStop    `json:"stops"`
	Segments []TripRouteSegment `json:"segments,omitempty"`
}

type TripRouteStop struct {
	ID          string  `json:"id"`
	Index       int     `json:"index"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Duration    string  `json:"duration"`
	Description string  `json:"description"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	PoiID       string  `json:"poi_id,omitempty"`
}

type TripRouteSegment struct {
	FromID         string `json:"from_id"`
	ToID           string `json:"to_id"`
	Mode           string `json:"mode"`
	Duration       string `json:"duration"`
	DistanceMeters int    `json:"distance_meters,omitempty"`
}

type TripRouteSourceStatus struct {
	LiveDataAvailable bool   `json:"live_data_available"`
	Description       string `json:"description"`
}

type TripRouteRepairInput struct {
	ValidationError error
	PreviousResult  string
	Attempt         int
	MaxAttempts     int
}

const tripRouteFailureMessage = "路线结构校验失败，请重试规划。"

var (
	tripRouteFencePattern  = regexp.MustCompile("(?is)```json\\s+trip_route\\s*(\\{.*?\\})\\s*```")
	tripRouteStatusPattern = regexp.MustCompile(`(?i)(mcp|tool|tool_call|genui_tool|validate_ticket_plan|write_plan|search_direct_tickets|find_split_ticket_plans|source_status|工具|调用|状态|正在|校验过程|数据不可用|不可用声明|无法访问|实时票源)`)
)

func BuildTripRoute(result string) *TripRoute {
	route, err := ParseTripRoute(result)
	if err != nil {
		return nil
	}
	return route
}

func ParseTripRoute(result string) (*TripRoute, error) {
	raw, err := extractTripRouteJSON(result)
	if err != nil {
		return nil, err
	}
	var instance any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&instance); err != nil {
		return nil, err
	}
	schema, err := compileTripRouteSchema()
	if err != nil {
		return nil, err
	}
	if err := schema.Validate(instance); err != nil {
		return nil, err
	}

	var route TripRoute
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&route); err != nil {
		return nil, err
	}
	if err := validateTripRoute(route); err != nil {
		return nil, err
	}
	return &route, nil
}

func StripTripRouteBlocks(result string) string {
	return strings.TrimSpace(tripRouteFencePattern.ReplaceAllString(result, ""))
}

func BuildTripRouteRepairPrompt(input TripRouteRepairInput) string {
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
	previous := truncateForRepairPrompt(input.PreviousResult, 6000)
	template := "旅行路线结构化结果没有通过后端严格校验，请修正最终输出。这是第 %d/%d 次修复机会。\n\n" +
		"校验错误：\n%s\n\n" +
		"必须遵守：\n" +
		"1. 只重新输出一个 fenced JSON 块，格式必须是 ```json trip_route。\n" +
		"2. JSON 顶层只能包含 destination、title、summary、days、source_status。\n" +
		"3. days 至少 1 天，每天 stops 至少 1 个；地图展示的每个 stop 必须有真实经纬度。\n" +
		"4. stop id 必须唯一；segments 的 from_id/to_id 必须引用同一天已有 stop。\n" +
		"5. 不要加入 unknown 字段，不要在字段里写工具调用、工具状态、校验过程、source_status 文本或数据不可用声明。\n" +
		"6. 如果没有真实可用地点坐标，不要编造坐标；用一句中文说明无法形成结构化路线。\n\n" +
		"正确格式示例：\n" +
		"```json trip_route\n" +
		"{\n" +
		"  \"destination\": \"大连市\",\n" +
		"  \"title\": \"大连 1 日滨海路线\",\n" +
		"  \"summary\": \"围绕星海湾安排的轻量路线。\",\n" +
		"  \"days\": [\n" +
		"    {\n" +
		"      \"date\": \"2026-07-04\",\n" +
		"      \"label\": \"Day 1\",\n" +
		"      \"theme\": \"星海湾沿海\",\n" +
		"      \"stops\": [\n" +
		"        {\n" +
		"          \"id\": \"day1_stop1\",\n" +
		"          \"index\": 1,\n" +
		"          \"name\": \"星海广场\",\n" +
		"          \"category\": \"城市地标\",\n" +
		"          \"start_time\": \"09:00\",\n" +
		"          \"end_time\": \"11:00\",\n" +
		"          \"duration\": \"2 小时\",\n" +
		"          \"description\": \"适合上午慢逛的滨海广场。\",\n" +
		"          \"lat\": 38.880426,\n" +
		"          \"lng\": 121.588739,\n" +
		"          \"poi_id\": \"amap:B019B13TYL\"\n" +
		"        }\n" +
		"      ],\n" +
		"      \"segments\": []\n" +
		"    }\n" +
		"  ],\n" +
		"  \"source_status\": {\"live_data_available\": true, \"description\": \"基于可用地点信息生成。\"}\n" +
		"}\n" +
		"```\n\n" +
		"上一轮输出：\n%s"
	return fmt.Sprintf(template, attempt, maxAttempts, errText, previous)
}

func extractTripRouteJSON(result string) ([]byte, error) {
	matches := tripRouteFencePattern.FindAllStringSubmatch(result, -1)
	if len(matches) == 0 {
		return nil, errors.New("trip_route block not found")
	}
	if len(matches) > 1 {
		return nil, errors.New("multiple trip_route blocks found")
	}
	if len(matches[0]) < 2 {
		return nil, errors.New("trip_route JSON not found")
	}
	return []byte(strings.TrimSpace(matches[0][1])), nil
}

func compileTripRouteSchema() (*jsonschema.Schema, error) {
	schemaDoc := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"destination", "title", "summary", "days"},
		"properties": map[string]any{
			"destination": stringSchema(),
			"title":       stringSchema(),
			"summary":     stringSchema(),
			"days": map[string]any{
				"type":     "array",
				"minItems": 1,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []any{"date", "label", "theme", "stops"},
					"properties": map[string]any{
						"date":  stringSchema(),
						"label": stringSchema(),
						"theme": stringSchema(),
						"stops": map[string]any{
							"type":     "array",
							"minItems": 1,
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []any{"id", "index", "name", "category", "start_time", "end_time", "duration", "description", "lat", "lng"},
								"properties": map[string]any{
									"id":          stringSchema(),
									"index":       map[string]any{"type": "integer", "minimum": 1},
									"name":        stringSchema(),
									"category":    stringSchema(),
									"start_time":  stringSchema(),
									"end_time":    stringSchema(),
									"duration":    stringSchema(),
									"description": stringSchema(),
									"lat":         map[string]any{"type": "number", "minimum": -90, "maximum": 90},
									"lng":         map[string]any{"type": "number", "minimum": -180, "maximum": 180},
									"poi_id":      map[string]any{"type": "string"},
								},
							},
						},
						"segments": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []any{"from_id", "to_id", "mode", "duration"},
								"properties": map[string]any{
									"from_id":         stringSchema(),
									"to_id":           stringSchema(),
									"mode":            stringSchema(),
									"duration":        stringSchema(),
									"distance_meters": map[string]any{"type": "integer", "minimum": 0},
								},
							},
						},
					},
				},
			},
			"source_status": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []any{"live_data_available", "description"},
				"properties": map[string]any{
					"live_data_available": map[string]any{"type": "boolean"},
					"description":         stringSchema(),
				},
			},
		},
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("trip_route.schema.json", schemaDoc); err != nil {
		return nil, err
	}
	return compiler.Compile("trip_route.schema.json")
}

func validateTripRoute(route TripRoute) error {
	if len(route.Days) == 0 {
		return errors.New("days must not be empty")
	}
	if containsTripRouteStatusText(route.Destination, route.Title, route.Summary) {
		return errors.New("trip route contains tool/status text")
	}
	if route.SourceStatus != nil && containsTripRouteStatusText(route.SourceStatus.Description) {
		return errors.New("trip route source status contains tool/status text")
	}
	for dayIndex, day := range route.Days {
		if len(day.Stops) == 0 {
			return fmt.Errorf("day %d stops must not be empty", dayIndex+1)
		}
		if containsTripRouteStatusText(day.Date, day.Label, day.Theme) {
			return fmt.Errorf("day %d contains tool/status text", dayIndex+1)
		}
		stopIDs := map[string]struct{}{}
		for _, stop := range day.Stops {
			if _, ok := stopIDs[stop.ID]; ok {
				return fmt.Errorf("duplicate stop id %q", stop.ID)
			}
			stopIDs[stop.ID] = struct{}{}
			if stop.Lat == 0 && stop.Lng == 0 {
				return fmt.Errorf("stop %q has empty coordinates", stop.ID)
			}
			if containsTripRouteStatusText(stop.ID, stop.Name, stop.Category, stop.StartTime, stop.EndTime, stop.Duration, stop.Description, stop.PoiID) {
				return fmt.Errorf("stop %q contains tool/status text", stop.ID)
			}
		}
		for _, segment := range day.Segments {
			if _, ok := stopIDs[segment.FromID]; !ok {
				return fmt.Errorf("segment from_id %q does not reference a stop", segment.FromID)
			}
			if _, ok := stopIDs[segment.ToID]; !ok {
				return fmt.Errorf("segment to_id %q does not reference a stop", segment.ToID)
			}
			if containsTripRouteStatusText(segment.FromID, segment.ToID, segment.Mode, segment.Duration) {
				return errors.New("segment contains tool/status text")
			}
		}
	}
	return nil
}

func containsTripRouteStatusText(values ...string) bool {
	for _, value := range values {
		if tripRouteStatusPattern.MatchString(value) {
			return true
		}
	}
	return false
}
