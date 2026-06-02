package tools

import (
	"context"
	"fmt"

	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func New12306MCPTools(ctx context.Context) ([]tool.BaseTool, func(), error) {
	cli, err := client.NewStdioMCPClient("npx", nil, "-y", "12306-mcp")
	if err != nil {
		return nil, nil, fmt.Errorf("create stdio mcp client: %w", err)
	}

	if err := cli.Start(ctx); err != nil {
		return nil, nil, fmt.Errorf("start stdio mcp client: %w", err)
	}

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{
		Name:    "1zTrip-server",
		Version: "0.0.1",
	}

	if _, err := cli.Initialize(ctx, initReq); err != nil {
		_ = cli.Close()
		return nil, nil, fmt.Errorf("initialize stdio mcp client: %w", err)
	}

	tools, err := mcpp.GetTools(ctx, &mcpp.Config{Cli: cli})
	if err != nil {
		_ = cli.Close()
		return nil, nil, fmt.Errorf("get mcp tools: %w", err)
	}

	return tools, func() {
		_ = cli.Close()
	}, nil
}
