package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

const JSONOutputToolName = "json-output"

type JSONOutputParams struct {
	Role    string `json:"role" jsonschema:"required" jsonschema_description:"Response role value to include in the JSON payload"`
	Message string `json:"message" jsonschema:"required" jsonschema_description:"Final message content to include in the JSON payload"`
}

type jsonOutputResult struct {
	Role    string `json:"role"`
	Message string `json:"message"`
}

func BuildJSONOutput(_ context.Context, params JSONOutputParams) (string, error) {
	result := jsonOutputResult{
		Role:    strings.TrimSpace(params.Role),
		Message: strings.TrimSpace(params.Message),
	}
	payload, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

func NewJSONOutputTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		JSONOutputToolName,
		"Convert the prepared final answer into strict JSON with role and message fields only",
		BuildJSONOutput,
	)
}
