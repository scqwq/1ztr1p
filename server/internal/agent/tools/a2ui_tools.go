package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

const GenUIToolName = "genui_tool"

type a2uiNoopTool struct {
	name   string
	desc   string
	params map[string]*schema.ParameterInfo
}

func (t *a2uiNoopTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name:        t.name,
		Desc:        t.desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(t.params),
	}, nil
}

func (t *a2uiNoopTool) Run(_ context.Context, _ string, _ ...tool.Option) (string, error) {
	return `{"status":"ok"}`, nil
}

type genUITool struct{}

func NewGenUITool() (tool.InvokableTool, error) {
	return &genUITool{}, nil
}

func (t *genUITool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: GenUIToolName,
		Desc: "Render A2UI v0.9 generative UI for travel responses. Use this for rich plans, route maps, tickets, weather cards, and interactive UI. Always include a concise Markdown text fallback in the final assistant answer.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"version": {
				Type:     schema.String,
				Desc:     `A2UI protocol version. Must be "v0.9".`,
				Required: true,
			},
			"createSurface": {
				Type:     schema.Object,
				Desc:     "Create a UI surface. Include surfaceId, catalogId, and optional sendDataModel.",
				Required: false,
			},
			"updateComponents": {
				Type:     schema.Object,
				Desc:     "Update components on a surface. Include surfaceId and components. Components may include WeatherCard, TicketCard, TripSearchForm, or RouteMapCard.",
				Required: false,
			},
			"updateDataModel": {
				Type:     schema.Object,
				Desc:     "Update the data model for a surface.",
				Required: false,
			},
			"deleteSurface": {
				Type:     schema.Object,
				Desc:     "Delete a UI surface by surfaceId.",
				Required: false,
			},
		}),
	}, nil
}

func (t *genUITool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	normalized, err := NormalizeGenUIToolArguments(argumentsInJSON)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`{"ok":true,"rendered":true,"message":%s}`, normalized), nil
}

func NormalizeGenUIToolArguments(argumentsInJSON string) (string, error) {
	var payload map[string]any
	if err := json.Unmarshal([]byte(argumentsInJSON), &payload); err != nil {
		return "", fmt.Errorf("genui_tool arguments must be JSON: %w", err)
	}
	if wrapped, ok := payload["message"].(map[string]any); ok {
		payload = wrapped
	}
	version, _ := payload["version"].(string)
	if version != "v0.9" {
		return "", fmt.Errorf(`genui_tool version must be "v0.9"`)
	}
	actionCount := 0
	for _, key := range []string{"createSurface", "updateComponents", "updateDataModel", "deleteSurface"} {
		if _, ok := payload[key]; ok {
			actionCount++
		}
	}
	if actionCount != 1 {
		return "", fmt.Errorf("genui_tool requires exactly one A2UI action")
	}
	normalized, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal genui_tool payload: %w", err)
	}
	return strings.TrimSpace(string(normalized)), nil
}

func A2UITools() ([]tool.BaseTool, error) {
	createSurface := &a2uiNoopTool{
		name: "createSurface",
		desc: "Create a new A2UI v0.9 surface. This only creates the surface; use updateComponents to display content.",
		params: map[string]*schema.ParameterInfo{
			"surfaceId": {
				Type:     schema.String,
				Desc:     "A unique ID for this surface, e.g. 'weather_main'",
				Required: true,
			},
			"catalogId": {
				Type:     schema.String,
				Desc:     "Catalog ID for this surface, e.g. 'com.1ztrip.travel_catalog'",
				Required: true,
			},
			"sendDataModel": {
				Type:     schema.Boolean,
				Desc:     "Whether the client should send data model updates back to the agent",
				Required: false,
			},
		},
	}

	updateComponents := &a2uiNoopTool{
		name: "updateComponents",
		desc: "Add or update A2UI components on an existing surface. Include a component with id 'root'.",
		params: map[string]*schema.ParameterInfo{
			"surfaceId": {
				Type:     schema.String,
				Desc:     "ID of the surface to update",
				Required: true,
			},
			"components": {
				Type:     schema.Array,
				Desc:     "Array of component objects. Each has id, component, and component properties. One component must have id 'root'.",
				Required: true,
			},
		},
	}

	updateDataModel := &a2uiNoopTool{
		name: "updateDataModel",
		desc: "Update the data model for a surface.",
		params: map[string]*schema.ParameterInfo{
			"surfaceId": {
				Type:     schema.String,
				Desc:     "ID of the surface",
				Required: true,
			},
			"path": {
				Type:     schema.String,
				Desc:     "Data path to update, e.g. '/' or '/fromCity'",
				Required: false,
			},
			"value": {
				Type:     schema.Object,
				Desc:     "New value to write at the path",
				Required: true,
			},
		},
	}

	deleteSurface := &a2uiNoopTool{
		name: "deleteSurface",
		desc: "Delete a surface.",
		params: map[string]*schema.ParameterInfo{
			"surfaceId": {
				Type:     schema.String,
				Desc:     "ID of the surface to delete",
				Required: true,
			},
		},
	}

	return []tool.BaseTool{createSurface, updateComponents, updateDataModel, deleteSurface}, nil
}
