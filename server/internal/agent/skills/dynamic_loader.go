package skill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// DynamicRouteResolver selects 1zTrip business skills without consuming a
// generative chat-model turn. It is deliberately small so Router can fall back
// to its existing LLM implementation when the external decision service fails.
type DynamicRouteResolver interface {
	Route(context.Context, string) (RouteResult, error)
	Close() error
}

type dynamicSkillRouter struct {
	client   *client.Client
	registry Registry
	timeout  time.Duration
	topK     int
}

type dynamicSkillCandidate struct {
	Name    string  `json:"name"`
	Score   float64 `json:"score"`
	AbsPath string  `json:"abs_path"`
}

// NewDynamicSkillRouter starts the configured dynamic-skill-loader MCP
// process and initializes it once for the lifetime of the chat service.
func NewDynamicSkillRouter(ctx context.Context, cfg config.DynamicSkillLoaderConfig, logger *slog.Logger) (DynamicRouteResolver, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	if strings.TrimSpace(cfg.Command) == "" {
		return nil, errors.New("dynamic skill loader command is empty")
	}
	if strings.TrimSpace(cfg.Arguments) == "" {
		return nil, errors.New("dynamic skill loader arguments are empty")
	}
	if strings.TrimSpace(cfg.SkillsDir) == "" {
		return nil, errors.New("dynamic skill loader skills directory is empty")
	}
	if cfg.TopK < 1 {
		return nil, errors.New("dynamic skill loader top_k is invalid")
	}
	if strings.TrimSpace(os.Getenv("TYPESAFE_API_KEY")) == "" {
		return nil, errors.New("TYPESAFE_API_KEY is required when dynamic skill loading is enabled")
	}

	args := strings.Fields(cfg.Arguments)
	args = append(args, "--skills-dir", cfg.SkillsDir)
	cli, err := client.NewStdioMCPClient(cfg.Command, nil, args...)
	if err != nil {
		return nil, fmt.Errorf("start dynamic skill loader: %w", err)
	}

	timeout := time.Duration(cfg.TimeoutMilliseconds) * time.Millisecond
	if timeout <= 0 {
		timeout = 1200 * time.Millisecond
	}
	initCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request := mcp.InitializeRequest{}
	request.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	request.Params.ClientInfo = mcp.Implementation{Name: "1zTrip-server", Version: "0.0.1"}
	if _, err := cli.Initialize(initCtx, request); err != nil {
		_ = cli.Close()
		return nil, fmt.Errorf("initialize dynamic skill loader: %w", err)
	}

	if logger != nil {
		logger.Info("dynamic_skill_loader_ready", slog.String("skills_dir", cfg.SkillsDir), slog.Int("top_k", cfg.TopK))
	}
	return &dynamicSkillRouter{
		client:   cli,
		registry: NewRegistry(),
		timeout:  timeout,
		topK:     cfg.TopK,
	}, nil
}

func (r *dynamicSkillRouter) Route(ctx context.Context, content string) (RouteResult, error) {
	if r == nil || r.client == nil {
		return RouteResult{}, errors.New("dynamic skill loader is unavailable")
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return RouteResult{}, errors.New("empty skill routing input")
	}

	callCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	request := mcp.CallToolRequest{}
	request.Params.Name = "retrieve_skills"
	request.Params.Arguments = map[string]any{
		"keyword":          []string{"travel", truncateDynamicSkillInput(content, 512)},
		"original_request": truncateDynamicSkillInput(content, 4096),
		"top_k":            r.topK,
	}
	result, err := r.client.CallTool(callCtx, request)
	if err != nil {
		return RouteResult{}, fmt.Errorf("retrieve dynamic skills: %w", err)
	}
	if result == nil || result.IsError {
		return RouteResult{}, errors.New("dynamic skill loader returned an error")
	}

	candidates, err := parseDynamicSkillCandidates(result)
	if err != nil {
		return RouteResult{}, err
	}
	return r.routeFromCandidates(candidates)
}

func (r *dynamicSkillRouter) routeFromCandidates(candidates []dynamicSkillCandidate) (RouteResult, error) {
	if len(candidates) == 0 {
		return RouteResult{}, errors.New("dynamic skill loader returned no skills")
	}

	byEinoName := make(map[string]string)
	for _, definition := range r.registry.Definitions() {
		byEinoName[definition.EinoSkill] = definition.Name
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})
	skills := make([]string, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	var lead dynamicSkillCandidate
	leadFound := false
	for _, candidate := range candidates {
		businessName, ok := byEinoName[strings.TrimSpace(candidate.Name)]
		if !ok {
			continue
		}
		if _, exists := seen[businessName]; exists {
			continue
		}
		seen[businessName] = struct{}{}
		skills = append(skills, businessName)
		if !leadFound {
			lead = candidate
			leadFound = true
		}
	}
	if len(skills) == 0 {
		return RouteResult{}, errors.New("dynamic skill loader returned no 1zTrip skills")
	}

	return RouteResult{
		Skills:     skills,
		Confidence: lead.Score,
		Reason:     fmt.Sprintf("Jev selected %s (score %.2f)", lead.Name, lead.Score),
		Source:     "dynamic_skill_loader",
	}, nil
}

func (r *dynamicSkillRouter) Close() error {
	if r == nil || r.client == nil {
		return nil
	}
	return r.client.Close()
}

func parseDynamicSkillCandidates(result *mcp.CallToolResult) ([]dynamicSkillCandidate, error) {
	for _, item := range result.Content {
		text, ok := item.(mcp.TextContent)
		if !ok || strings.TrimSpace(text.Text) == "" {
			continue
		}
		var payload map[string]dynamicSkillCandidate
		if err := json.Unmarshal([]byte(text.Text), &payload); err != nil {
			continue
		}
		candidates := make([]dynamicSkillCandidate, 0, len(payload))
		for _, candidate := range payload {
			if strings.TrimSpace(candidate.Name) != "" {
				candidates = append(candidates, candidate)
			}
		}
		if len(candidates) > 0 {
			return candidates, nil
		}
	}
	return nil, errors.New("dynamic skill loader returned no parseable skill payload")
}

func truncateDynamicSkillInput(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes])
}
