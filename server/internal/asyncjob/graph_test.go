package asyncjob

import (
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
)

func TestBuildAsyncGraphIncludesInitialPhaseNodes(t *testing.T) {
	graph := BuildAsyncGraph(Snapshot{
		Status:    StatusPending,
		UpdatedAt: time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC),
	})

	if graph.Version != "v1" {
		t.Fatalf("Version = %q, want v1", graph.Version)
	}
	if len(graph.PhaseNodes) < 5 {
		t.Fatalf("len(PhaseNodes) = %d, want at least 5", len(graph.PhaseNodes))
	}
	if graph.PhaseNodes[0].Status != GraphNodeRunning {
		t.Fatalf("first phase status = %q, want running", graph.PhaseNodes[0].Status)
	}
	if len(graph.Edges) == 0 {
		t.Fatal("graph should include phase edges")
	}
}

func TestBuildAsyncGraphAddsDedupedToolNodes(t *testing.T) {
	graph := BuildAsyncGraph(Snapshot{
		Status: StatusRunning,
		Chunks: []agent.ChatChunk{
			{Type: agent.ChunkTypeTool, Content: "call", ToolName: "search_direct_tickets"},
			{Type: agent.ChunkTypeTool, Content: "call again", ToolName: "search_direct_tickets"},
		},
		UpdatedAt: time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC),
	})

	count := 0
	var status GraphNodeStatus
	for _, node := range graph.PhaseNodes {
		if node.ID == "tool_search_direct_tickets" {
			count++
			status = node.Status
		}
	}
	if count != 1 {
		t.Fatalf("tool node count = %d, want 1", count)
	}
	if status != GraphNodeRunning {
		t.Fatalf("tool status = %q, want running", status)
	}
}

func TestBuildAsyncGraphParsesRouteNodesFromMarkdown(t *testing.T) {
	graph := BuildAsyncGraph(Snapshot{
		Status: StatusSucceeded,
		Result: `
## 第一天 大连市区
1. 中山广场
2. 俄罗斯风情街

DAY 2 海边路线
- 星海广场
`,
		UpdatedAt: time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC),
	})

	if len(graph.RouteNodes) < 4 {
		t.Fatalf("len(RouteNodes) = %d, want at least 4", len(graph.RouteNodes))
	}
	if graph.RouteNodes[0].Label != "第一天" {
		t.Fatalf("first route label = %q, want 第一天", graph.RouteNodes[0].Label)
	}
	for _, node := range graph.RouteNodes {
		if node.Status != GraphNodeSucceeded {
			t.Fatalf("route node %s status = %q, want succeeded", node.ID, node.Status)
		}
	}
}

func TestBuildAsyncGraphMarksFailedNode(t *testing.T) {
	graph := BuildAsyncGraph(Snapshot{
		Status: StatusFailed,
		Chunks: []agent.ChatChunk{
			{Type: agent.ChunkTypeText, Content: "started"},
		},
		UpdatedAt: time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC),
	})

	foundFailed := false
	for _, node := range graph.PhaseNodes {
		if node.Status == GraphNodeFailed {
			foundFailed = true
			break
		}
	}
	if !foundFailed {
		t.Fatal("failed graph should contain a failed phase node")
	}
}
