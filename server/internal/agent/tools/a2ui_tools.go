package tools

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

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
