package asyncjob

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
)

const asyncGraphVersion = "v1"

type GraphNodeStatus string

const (
	GraphNodePending   GraphNodeStatus = "pending"
	GraphNodeRunning   GraphNodeStatus = "running"
	GraphNodeSucceeded GraphNodeStatus = "succeeded"
	GraphNodeFailed    GraphNodeStatus = "failed"
)

type AsyncGraph struct {
	Version    string           `json:"version"`
	PhaseNodes []AsyncGraphNode `json:"phase_nodes"`
	RouteNodes []AsyncGraphNode `json:"route_nodes"`
	Edges      []AsyncGraphEdge `json:"edges"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

type AsyncGraphNode struct {
	ID       string          `json:"id"`
	Label    string          `json:"label"`
	Subtitle string          `json:"subtitle,omitempty"`
	Type     string          `json:"type"`
	Status   GraphNodeStatus `json:"status"`
	Icon     string          `json:"icon,omitempty"`
}

type AsyncGraphEdge struct {
	ID     string `json:"id"`
	FromID string `json:"from_id"`
	ToID   string `json:"to_id"`
	Type   string `json:"type"`
}

type phaseTemplate struct {
	id       string
	label    string
	subtitle string
	icon     string
}

var basePhaseTemplates = []phaseTemplate{
	{id: "phase_understand", label: "理解需求", subtitle: "提取目的地、日期和偏好", icon: "search"},
	{id: "phase_tools", label: "调用工具", subtitle: "查询票务、天气和路线信息", icon: "build"},
	{id: "phase_plan", label: "规划路线", subtitle: "组合候选方案并排序", icon: "route"},
	{id: "phase_validate", label: "校验方案", subtitle: "检查时间、预算和约束", icon: "check"},
	{id: "phase_result", label: "生成结果", subtitle: "输出可读旅行计划", icon: "flag"},
}

var (
	routeHeadingPattern = regexp.MustCompile(`(?i)^\s*(?:#{1,6}\s*)?(第\s*[一二三四五六七八九十\d]+\s*天|day\s*\d+|(?:\d{1,2}[./-]\d{1,2})(?:\s*[^\n]*)?)`)
	routeItemPattern    = regexp.MustCompile(`^\s*(?:[-*]\s+|\d+[.、]\s*)(.+)$`)
)

func BuildAsyncGraph(snapshot Snapshot) AsyncGraph {
	phaseNodes := buildPhaseNodes(snapshot)
	routeNodes := buildRouteNodes(snapshot.Result, snapshot.Status)
	edges := make([]AsyncGraphEdge, 0, len(phaseNodes)+len(routeNodes))
	edges = append(edges, chainEdges(phaseNodes, "phase")...)
	edges = append(edges, chainEdges(routeNodes, "route")...)

	updatedAt := snapshot.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}
	return AsyncGraph{
		Version:    asyncGraphVersion,
		PhaseNodes: phaseNodes,
		RouteNodes: routeNodes,
		Edges:      edges,
		UpdatedAt:  updatedAt,
	}
}

func buildPhaseNodes(snapshot Snapshot) []AsyncGraphNode {
	nodes := make([]AsyncGraphNode, 0, len(basePhaseTemplates)+len(snapshot.Chunks))
	for _, item := range basePhaseTemplates {
		nodes = append(nodes, AsyncGraphNode{
			ID:       item.id,
			Label:    item.label,
			Subtitle: item.subtitle,
			Type:     "phase",
			Status:   basePhaseStatus(item.id, snapshot),
			Icon:     item.icon,
		})
	}

	toolIndexes := map[string]int{}
	for _, chunk := range snapshot.Chunks {
		if chunk.Type != agent.ChunkTypeTool {
			continue
		}
		name := strings.TrimSpace(chunk.ToolName)
		if name == "" {
			name = "tool"
		}
		id := "tool_" + normalizeGraphID(name)
		status := GraphNodeSucceeded
		if snapshot.Status == StatusRunning && isLastToolChunk(snapshot.Chunks, chunk) {
			status = GraphNodeRunning
		}
		if index, ok := toolIndexes[id]; ok {
			nodes[index].Status = status
			continue
		}
		toolIndexes[id] = len(nodes)
		nodes = append(nodes, AsyncGraphNode{
			ID:       id,
			Label:    toolDisplayName(name),
			Subtitle: compactGraphText(chunk.Content, 44),
			Type:     "tool",
			Status:   status,
			Icon:     "build",
		})
	}

	if snapshot.Status == StatusFailed && len(nodes) > 0 {
		for i := len(nodes) - 1; i >= 0; i-- {
			if nodes[i].Status == GraphNodeRunning || nodes[i].Status == GraphNodePending {
				nodes[i].Status = GraphNodeFailed
				break
			}
		}
	}
	return nodes
}

func basePhaseStatus(id string, snapshot Snapshot) GraphNodeStatus {
	if snapshot.Status == StatusPending {
		if id == "phase_understand" {
			return GraphNodeRunning
		}
		return GraphNodePending
	}
	if snapshot.Status == StatusSucceeded {
		return GraphNodeSucceeded
	}
	if snapshot.Status == StatusFailed {
		switch id {
		case "phase_understand":
			return GraphNodeSucceeded
		case "phase_result":
			return GraphNodeFailed
		default:
			if len(snapshot.Chunks) == 0 {
				return GraphNodeFailed
			}
			return GraphNodeSucceeded
		}
	}

	hasTool := hasToolChunk(snapshot.Chunks)
	hasText := strings.TrimSpace(snapshot.Result) != ""
	switch id {
	case "phase_understand":
		return GraphNodeSucceeded
	case "phase_tools":
		if hasTool {
			return GraphNodeSucceeded
		}
		return GraphNodeRunning
	case "phase_plan":
		if hasText {
			return GraphNodeRunning
		}
		return GraphNodePending
	case "phase_validate", "phase_result":
		return GraphNodePending
	default:
		return GraphNodePending
	}
}

func buildRouteNodes(result string, status Status) []AsyncGraphNode {
	result = strings.TrimSpace(result)
	if result == "" {
		return nil
	}

	nodes := make([]AsyncGraphNode, 0, 8)
	lines := strings.Split(result, "\n")
	currentDay := ""
	for _, raw := range lines {
		line := strings.TrimSpace(strings.Trim(raw, "`#>"))
		if line == "" || strings.HasPrefix(line, "|") {
			continue
		}
		if match := routeHeadingPattern.FindStringSubmatch(line); len(match) > 1 {
			label := compactGraphText(match[1], 22)
			if label != "" && !routeNodeLabelExists(nodes, label) {
				currentDay = label
				nodes = append(nodes, AsyncGraphNode{
					ID:       fmt.Sprintf("route_%02d", len(nodes)+1),
					Label:    label,
					Subtitle: compactGraphText(strings.TrimSpace(strings.TrimPrefix(line, match[1])), 36),
					Type:     "route_day",
					Status:   routeStatus(status),
					Icon:     "calendar",
				})
			}
			continue
		}
		if match := routeItemPattern.FindStringSubmatch(line); len(match) > 1 {
			label := compactGraphText(match[1], 28)
			if label == "" {
				continue
			}
			subtitle := currentDay
			if subtitle == "" {
				subtitle = "路线节点"
			}
			nodes = append(nodes, AsyncGraphNode{
				ID:       fmt.Sprintf("route_%02d", len(nodes)+1),
				Label:    label,
				Subtitle: subtitle,
				Type:     "route_stop",
				Status:   routeStatus(status),
				Icon:     "place",
			})
		}
		if len(nodes) >= 12 {
			break
		}
	}
	return nodes
}

func routeStatus(status Status) GraphNodeStatus {
	if status == StatusFailed {
		return GraphNodeFailed
	}
	if status == StatusSucceeded {
		return GraphNodeSucceeded
	}
	return GraphNodeRunning
}

func chainEdges(nodes []AsyncGraphNode, edgeType string) []AsyncGraphEdge {
	if len(nodes) < 2 {
		return nil
	}
	edges := make([]AsyncGraphEdge, 0, len(nodes)-1)
	for i := 1; i < len(nodes); i++ {
		edges = append(edges, AsyncGraphEdge{
			ID:     fmt.Sprintf("%s_edge_%02d", edgeType, i),
			FromID: nodes[i-1].ID,
			ToID:   nodes[i].ID,
			Type:   edgeType,
		})
	}
	return edges
}

func hasToolChunk(chunks []agent.ChatChunk) bool {
	for _, chunk := range chunks {
		if chunk.Type == agent.ChunkTypeTool {
			return true
		}
	}
	return false
}

func isLastToolChunk(chunks []agent.ChatChunk, target agent.ChatChunk) bool {
	for i := len(chunks) - 1; i >= 0; i-- {
		if chunks[i].Type != agent.ChunkTypeTool {
			continue
		}
		return chunks[i].ToolName == target.ToolName && chunks[i].Content == target.Content
	}
	return false
}

func routeNodeLabelExists(nodes []AsyncGraphNode, label string) bool {
	for _, node := range nodes {
		if node.Label == label {
			return true
		}
	}
	return false
}

func normalizeGraphID(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '\u4e00' && r <= '\u9fff':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "tool"
	}
	return out
}

func toolDisplayName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "调用工具"
	}
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	return name
}

func compactGraphText(value string, maxRunes int) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
	value = strings.Join(strings.Fields(value), " ")
	if value == "" || maxRunes <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes]) + "..."
}
