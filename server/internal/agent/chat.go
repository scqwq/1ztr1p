package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	agentskill "github.com/aimmetal-tech/1ztrip/server/internal/agent/skills"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	redis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ChatResult struct {
	Content        string
	ConversationID *string
	GenUIChunks    []ChatChunk
}

type ChunkType string

const (
	ChunkTypeText  ChunkType = "text"
	ChunkTypeTool  ChunkType = "tool"
	ChunkTypeGenUI ChunkType = "genui"
)

type ChatChunk struct {
	Type     ChunkType `json:"type"`
	Content  string    `json:"content"`
	ToolName string    `json:"tool_name,omitempty"`
}

type ChatStream struct {
	Chunks <-chan ChatChunk // 流式的聊天响应块, 只读的通道, 用于流式传输ChatChunk
	Errors <-chan error     // 流式过程中可能出现的错误
}

type ChatService interface {
	Prepare(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *memory.Session, error)
	Chat(ctx context.Context, messages []*schema.Message) (ChatResult, error)
	Stream(ctx context.Context, messages []*schema.Message) ChatStream
	Close() error
}

type EinoChatService struct {
	specialists  map[string]*EinoChatService
	role         string
	planner      *journey.Planner
	liveTools    []tool.BaseTool
	agent        *adk.ChatModelAgent
	cleanup      func()
	logger       *slog.Logger
	conversation *memory.ConversationMemory
	router       *agentskill.Router
	executor     *agentskill.Executor
	webModels    []string
	jevAvailable bool
	userModels   *usermodel.Store
	streamRunner func(context.Context, []*schema.Message, chan ChatChunk, chan error)
}

func NewEinoChatService(ctx context.Context, openAICfg config.OpenAIConfig, databaseCfg config.DatabaseConfig, agentCfg config.AgentConfig, dynamicSkillCfg config.DynamicSkillLoaderConfig, externalCfg config.ExternalMCPConfig, db *gorm.DB, redisClient *redis.Client, logger *slog.Logger, stores ...*usermodel.Store) (*EinoChatService, error) {
	chatModel, err := configuredChatModel(ctx, openAICfg, logger, stores)
	if err != nil {
		return nil, fmt.Errorf("create failover chat model: %w", err)
	}
	// 获取工具目录和清理函数
	toolResultCache := database.NewRedisToolResultCache(redisClient, time.Duration(databaseCfg.RedisToolResultTTLMinutes)*time.Minute)
	toolsCatalog, cleanup, err := tools.ToolsCatalog(toolResultCache, agentCfg, externalCfg, logger)
	if err != nil {
		return nil, fmt.Errorf("create tools catalog: %w", err)
	}
	proposalTool, err := tools.NewJourneyProposalTool()
	if err != nil {
		cleanup()
		return nil, err
	}
	toolsCatalog = append(toolsCatalog, proposalTool)
	dynamicRouter, dynamicErr := agentskill.NewDynamicSkillRouter(ctx, dynamicSkillCfg, logger)
	if dynamicErr != nil && logger != nil {
		logger.Warn("dynamic_skill_loader_unavailable_falling_back_to_llm", slog.Any("error", dynamicErr))
	}

	router := agentskill.NewRouter(chatModel, logger, dynamicRouter)
	specialists := make(map[string]*EinoChatService)
	defer func() {
		if err != nil {
			cleanup()
			if dynamicRouter != nil {
				_ = dynamicRouter.Close()
			}
		}
	}()
	makeRuntime := func(name, instruction string) (*adk.ChatModelAgent, error) {
		selected, e := tools.ForRole(name, toolsCatalog)
		if e != nil {
			return nil, e
		}
		return adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
			Name: "travel_" + name, Description: instruction, Instruction: instruction,
			Model: chatModel, ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{Tools: selected}},
		})
	}
	chatAgent, err := makeRuntime("chat", strings.TrimSpace(baseAgentInstruction))
	if err != nil {
		return nil, err
	}
	for _, spec := range []struct{ role, primary, secondary, instruction string }{
		{"workspace", "", "", strings.TrimSpace(baseAgentInstruction)},
		{"json", "", "", strings.TrimSpace(baseAgentInstruction)},
		{"city", agentskill.TripPlanningSkill, agentskill.HotelSelectionSkill, "只规划当前停留。已有交通是不可修改的约束。按需查询天气、酒店和地图。涉及收费景点时按日期和套餐核实价格、库存与预约规则，门票总价计入对应地点 cost，未知费用和开放时间注明待核实，不可用时提供备选。请调用 propose_visit_changes 提交结构化日程。最终用简短 Markdown 概括安排和关键风险，不重复工具中的完整日程。"},
		{"route", agentskill.TransportCompareSkill, agentskill.TicketQuerySkill, "仅处理当前交通段。用 write_plan 解析本轮要求，以工具返回的最终条件查票。仅输出本次推荐的 plan_id，服务端会用本次实际报价生成简短 Markdown。"},
	} {
		var runtime *adk.ChatModelAgent
		runtime, err = makeRuntime(spec.role, spec.instruction)
		if err != nil {
			return nil, err
		}
		scopedRouter := router
		if spec.primary != "" {
			scopedRouter = router.Restricted(spec.primary, spec.secondary)
		}
		specialists[spec.role] = &EinoChatService{
			role: spec.role, agent: runtime, router: scopedRouter, executor: agentskill.NewExecutor(), logger: logger,
		}
	}
	// conver...是store实例，实现对话管理
	conversationHistoryCache := database.NewRedisConversationHistoryCache(redisClient, time.Duration(databaseCfg.RedisConversationCacheTTLMinutes)*time.Minute)
	conversationMemory, err := memory.NewConversationMemory(db, conversationHistoryCache, databaseCfg.RedisConversationCacheMaxEntries)
	if err != nil {
		return nil, fmt.Errorf("create conversation memory: %w", err)
	}

	//新增一个conversation
	cleanupAll := func() {
		if cleanup != nil {
			cleanup()
		}
		if dynamicRouter != nil {
			if err := dynamicRouter.Close(); err != nil && logger != nil {
				logger.Warn("close_dynamic_skill_loader_failed", slog.Any("error", err))
			}
		}
	}
	service := &EinoChatService{
		agent:        chatAgent,
		role:         "chat",
		specialists:  specialists,
		planner:      journey.NewPlanner(journey.NewMCPProvider(toolsCatalog), journey.LiveConnector{}),
		liveTools:    toolsCatalog,
		cleanup:      cleanupAll,
		logger:       logger,
		conversation: conversationMemory,
		router:       router,
		executor:     agentskill.NewExecutor(),
		webModels:    configuredModels(openAICfg),
		jevAvailable: dynamicRouter != nil,
	}
	if len(stores) != 0 {
		service.userModels = stores[0]
		service.webModels = nil
	}
	return service, nil
}

func (s *EinoChatService) UserModelName(ctx context.Context) (string, error) {
	if s.userModels == nil {
		return "", nil
	}
	settings, err := s.userModels.Settings(ctx, usermodel.UserID(ctx))
	if err != nil {
		return "", err
	}
	if !settings.HasAPIKey {
		return "", usermodel.ErrNotConfigured
	}
	return settings.Model, nil
}

type roleKey struct{}

func WithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, roleKey{}, role)
}
func (s *EinoChatService) configured(ctx context.Context) (*EinoChatService, context.Context, error) {
	role, _ := ctx.Value(roleKey{}).(string)
	if role == "" && journey.DraftFrom(ctx) != nil {
		role = "workspace"
	}
	if role == "" && config.ChatPreferencesFrom(ctx).JSONOutput {
		role = "json"
	}
	if role != "" && role != "chat" {
		child := s.specialists[role]
		if child == nil {
			return nil, ctx, errors.New("unavailable planning role")
		}
		if role == "json" {
			runner := *s
			runner.agent = child.agent
			if journey.Tickets(ctx) == nil {
				ctx = journey.WithTickets(ctx, &journey.TicketSession{Planner: s.planner})
			}
			return &runner, ctx, nil
		}
		if role == "city" && (journey.DraftFrom(ctx) == nil || journey.DraftFrom(ctx).City == nil) {
			return nil, ctx, errors.New("missing city scope")
		}
		if role == "route" && (journey.Tickets(ctx) == nil || journey.Tickets(ctx).Bound == nil) {
			return nil, ctx, errors.New("missing route scope")
		}
		return child, ctx, nil
	}
	if s.planner != nil && journey.Tickets(ctx) == nil {
		ctx = journey.WithTickets(ctx, &journey.TicketSession{Planner: s.planner})
	}
	return s, ctx, nil
}

// SetJourneyPlanner is called once during router construction, before serving requests.
func (s *EinoChatService) SetJourneyPlanner(p *journey.Planner) { s.planner = p }

func (s *EinoChatService) JourneyProvider() journey.Provider {
	return journey.NewMCPProvider(s.liveTools)
}

func configuredModels(cfg config.OpenAIConfig) []string {
	seen := make(map[string]bool)
	var models []string
	for _, route := range cfg.Routes {
		if route.Model != "" && !seen[route.Model] {
			seen[route.Model] = true
			models = append(models, route.Model)
		}
	}
	return models
}

func (s *EinoChatService) WebChatOptions() ([]string, bool) {
	return s.webModels, s.jevAvailable
}

func (s *EinoChatService) Close() error {
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
	return nil
}

// Conversation exposes the internal ConversationMemory for read-only operations.
func (s *EinoChatService) Conversation() *memory.ConversationMemory {
	return s.conversation
}

func (s *EinoChatService) Prepare(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *memory.Session, error) {
	runtimeMessages, session, _, _, err := s.prepareMessages(ctx, messages)
	return runtimeMessages, session, err
}

func (s *EinoChatService) Chat(ctx context.Context, messages []*schema.Message) (ChatResult, error) {
	s, ctx, err := s.configured(ctx)
	if err != nil {
		return ChatResult{}, err
	}
	// 为了middleware 加载之前拿到占位符，放置在离信息最近的位置，让加载/等待时间最少
	ctx = agentskill.WithRuntimeSkillTemplateData(ctx, messages)
	// chat.go中串行，故加载之前一定能拿到占位符
	// prepareMessages处理对话历史
	runtimeMessages, session, route, preparedCtx, err := s.prepareMessages(ctx, messages)
	if err != nil {
		s.logChatDebugError(ctx, "prepare_messages_failed", err)
		return ChatResult{}, err
	}
	ctx = preparedCtx
	ctx = agentskill.WithSelectedSkillReferences(ctx, route)

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: s.agent})
	iter := runner.Run(ctx, runtimeMessages)

	var last string
	generated := make([]*schema.Message, 0)
	genUIChunks := make([]ChatChunk, 0)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		msg, content, err := eventMessageAndContent(event)
		if err != nil {
			s.logChatDebugError(ctx, "chat_runner_event_failed", err)
			return ChatResult{}, err
		}
		if msg != nil {
			generated = append(generated, msg)
			genUIChunks = append(genUIChunks, genUIChunksFromMessage(msg)...)
		}
		if content != "" {
			last = content
		}
	}
	//持久化 调用saveCompletion
	if !config.ChatPreferencesFrom(ctx).SkipHistoryWrite {
		if err := s.persistReply(session, messages, generated, last); err != nil {
			s.logChatDebugError(ctx, "persist_reply_failed", err)
			return ChatResult{}, err
		}
	}

	var convID *string
	if session != nil {
		id := session.ID.String()
		convID = &id
	}

	return ChatResult{Content: last, ConversationID: convID, GenUIChunks: genUIChunks}, nil
}

// Stream 开始一个流式聊天处理。
//
// 接收者 s 指向 EinoChatService 实例，负责管理聊天服务配置。
//
// 参数 ctx 用于传递请求上下文，支持超时、取消等操作。
// 参数 messages 是一组对话消息（通常按时间顺序排列），类型为 []*schema.Message。
//
// 返回值 ChatStream 是一个流接口，调用方可通过其逐步接收流式响应内容。
func (s *EinoChatService) Stream(ctx context.Context, messages []*schema.Message) ChatStream {
	//TODO memory
	ctx = agentskill.WithRuntimeSkillTemplateData(ctx, messages)

	chunks := make(chan ChatChunk)
	errs := make(chan error, 1)

	go func() {
		defer close(chunks)
		defer close(errs)
		defer s.recoverStreamPanic(ctx, errs)

		if s.streamRunner != nil {
			s.streamRunner(ctx, messages, chunks, errs) // TODO
			return
		}
		s.runStream(ctx, messages, chunks, errs)
	}()

	return ChatStream{Chunks: chunks, Errors: errs}
}

func (s *EinoChatService) runStream(ctx context.Context, messages []*schema.Message, chunks chan ChatChunk, errs chan error) {
	s, ctx, err := s.configured(ctx)
	if err != nil {
		sendError(ctx, errs, err)
		return
	}
	// prepareMessages处理对话历史
	runtimeMessages, session, route, preparedCtx, err := s.prepareMessages(ctx, messages)
	if err != nil {
		s.logChatDebugError(ctx, "prepare_messages_stream_failed", err)
		sendError(ctx, errs, err)
		return
	}
	ctx = preparedCtx
	ctx = agentskill.WithSelectedSkillReferences(ctx, route)

	// 创建一个Runner，作为Agent运行的入口
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           s.agent,
		EnableStreaming: true, //启用流式输出
	})

	// 运行Agent，获得一个AgentEvent的迭代器
	iter := runner.Run(ctx, runtimeMessages)
	var assistantReply string
	generated := make([]*schema.Message, 0)
	streamedMessages := make([]*schema.Message, 0)

	// 循环处理AgentEvent，直到结束
	for {
		// 获取下一个事件
		event, ok := iter.Next()

		// 结束则退出循环
		if !ok {
			break
		}
		// 发送错误信息
		if event.Err != nil {
			s.logChatDebugError(ctx, "stream_runner_event_failed", event.Err)
			sendError(ctx, errs, event.Err)
			return
		}
		// 事件输出为空，继续等待下一个事件
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		// 获取事件中的消息输出
		output := event.Output.MessageOutput
		// 处理非流式输出
		if !output.IsStreaming {
			if output.Message != nil {
				generated = append(generated, output.Message)
			}
			if !unstreamReport(ctx, output, chunks, &assistantReply) {
				return
			}
			continue
		}

		// 处理流式输出
		if !streamReport(ctx, output.MessageStream, chunks, errs, &assistantReply, &streamedMessages) {
			return
		}
	}
	generated = append(generated, streamedMessages...)
	if config.ChatPreferencesFrom(ctx).SkipHistoryWrite {
		return
	}
	//持久化，调用saveCompletion
	if err := s.persistReply(session, messages, generated, assistantReply); err != nil {
		s.logChatDebugError(ctx, "persist_stream_reply_failed", err)
		sendError(ctx, errs, err)
	}
}

func (s *EinoChatService) recoverStreamPanic(ctx context.Context, errs chan error) {
	recovered := recover()
	if recovered == nil {
		return
	}
	if s.logger != nil {
		s.logger.ErrorContext(ctx, "agent_stream_panic_recovered",
			slog.Any("panic", recovered),
			slog.String("stack", string(debug.Stack())),
		)
	}
	sendError(ctx, errs, errors.New("agent stream failed"))
}

func eventMessageAndContent(event *adk.AgentEvent) (*schema.Message, string, error) {
	if event.Err != nil {
		return nil, "", event.Err
	}
	if event.Output == nil || event.Output.MessageOutput == nil {
		return nil, "", nil
	}

	msg, err := event.Output.MessageOutput.GetMessage()
	if err != nil {
		return nil, "", err
	}
	if msg == nil {
		return nil, "", nil
	}
	return msg, msg.Content, nil
}

// unStreamReport处理非流式输出
func unstreamReport(ctx context.Context, output *adk.MessageVariant, chunks chan ChatChunk, assistantReply *string) bool {
	if output.IsStreaming || output.Message == nil {
		return true
	}

	if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) > 0 {
		for _, tc := range output.Message.ToolCalls {
			if tc.Function.Name == tools.GenUIToolName {
				if !sendChunk(ctx, chunks, ChatChunk{
					Type:     ChunkTypeGenUI,
					Content:  tc.Function.Arguments,
					ToolName: tc.Function.Name,
				}) {
					return false
				}
				continue
			}
			if !sendChunk(ctx, chunks, ChatChunk{
				Type:     ChunkTypeTool,
				Content:  fmt.Sprintf("\n\n**<正在调用工具: %s>**\n\n", tc.Function.Name),
				ToolName: tc.Function.Name,
			}) {
				return false
			}
		}
	}

	if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) == 0 && output.Message.Content != "" {
		if assistantReply != nil {
			*assistantReply += output.Message.Content
		}
		if !sendChunk(ctx, chunks, ChatChunk{Type: ChunkTypeText, Content: output.Message.Content}) {
			return false
		}
	}
	return true
}

// streamReport处理流式输出
func streamReport(ctx context.Context, messageStream adk.MessageStream, chunks chan ChatChunk, errs chan error, assistantReply *string, generated *[]*schema.Message) bool {
	streamChunks := make([]*schema.Message, 0)
	for {
		msg, err := messageStream.Recv()
		if errors.Is(err, io.EOF) {
			if generated != nil && len(streamChunks) > 0 {
				merged, mergeErr := schema.ConcatMessages(streamChunks)
				if mergeErr != nil {
					sendError(ctx, errs, mergeErr)
					return false
				}
				*generated = append(*generated, merged)
			}
			return true
		}
		if err != nil {
			sendError(ctx, errs, err)
			return false
		}
		if msg != nil {
			streamChunks = append(streamChunks, msg)
			if msg.Role == schema.Assistant && len(msg.ToolCalls) > 0 {
				for _, tc := range msg.ToolCalls {
					if tc.Function.Name != "" {
						if tc.Function.Name == tools.GenUIToolName {
							if !sendChunk(ctx, chunks, ChatChunk{
								Type:     ChunkTypeGenUI,
								Content:  tc.Function.Arguments,
								ToolName: tc.Function.Name,
							}) {
								return false
							}
							continue
						}
						if !sendChunk(ctx, chunks, ChatChunk{
							Type:     ChunkTypeTool,
							Content:  fmt.Sprintf("\n\n**<正在调用工具: %s...>**\n\n", tc.Function.Name),
							ToolName: tc.Function.Name,
						}) {
							return false
						}
					}
				}
			}
			// 正常文本流
			if msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 && msg.Content != "" {
				if assistantReply != nil {
					*assistantReply += msg.Content
				}
				if !sendChunk(ctx, chunks, ChatChunk{Type: ChunkTypeText, Content: msg.Content}) {
					return false
				}
			}
		}
	}
}

func genUIChunksFromMessage(msg *schema.Message) []ChatChunk {
	if msg == nil || msg.Role != schema.Assistant || len(msg.ToolCalls) == 0 {
		return nil
	}
	chunks := make([]ChatChunk, 0, len(msg.ToolCalls))
	for _, tc := range msg.ToolCalls {
		if tc.Function.Name != tools.GenUIToolName {
			continue
		}
		chunks = append(chunks, ChatChunk{
			Type:     ChunkTypeGenUI,
			Content:  tc.Function.Arguments,
			ToolName: tc.Function.Name,
		})
	}
	return chunks
}

// === memory ===
func (s *EinoChatService) prepareMessages(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *memory.Session, agentskill.RouteResult, context.Context, error) {
	promptedMessages, route, err := s.prepareSkillPromptMessages(ctx, messages)
	if err != nil {
		return nil, nil, agentskill.RouteResult{}, ctx, err
	}
	if s.conversation == nil {
		return promptedMessages, nil, route, ctx, nil
	}
	runtimeMessages, session, err := s.conversation.Prepare(ctx, promptedMessages)
	if err != nil {
		return nil, nil, agentskill.RouteResult{}, ctx, err
	}
	return runtimeMessages, session, route, ctx, nil
}

// 接入skill
func (s *EinoChatService) prepareSkillPromptMessages(ctx context.Context, messages []*schema.Message) ([]*schema.Message, agentskill.RouteResult, error) {
	profiledMessages := messages
	if s.role != "city" && s.role != "route" {
		profiledMessages = promptMessagesForClient(messages, s.role == "workspace" || config.ChatPreferencesFrom(ctx).WebMarkdown)
	}
	if s.executor == nil {
		return profiledMessages, agentskill.RouteResult{}, nil
	}
	route := agentskill.RouteResult{
		Skills:     []string{agentskill.NormalChatSkill},
		Source:     "default",
		Confidence: 1,
		Reason:     "executor_without_router",
	}
	if s.router != nil {
		resolved, err := s.router.Route(ctx, messages)
		if err != nil {
			return nil, agentskill.RouteResult{}, err
		}
		route = resolved
	}
	importContext := agentskill.WithSelectedSkillReferences(ctx, route)
	promptMessages, err := s.executor.BuildPromptMessages(importContext, profiledMessages, route)
	if err != nil {
		return nil, agentskill.RouteResult{}, err
	}
	return promptMessages, route, nil
}

func (s *EinoChatService) persistReply(session *memory.Session, messages []*schema.Message, generated []*schema.Message, reply string) error {
	if s.conversation == nil || session == nil {
		return nil
	}
	return s.conversation.SaveCompletion(session, messages, generated, reply)
}

// === memory utils ===

func sendChunk(ctx context.Context, chunks chan ChatChunk, chunk ChatChunk) bool {
	select {
	case chunks <- chunk:
		return true
	case <-ctx.Done():
		return false
	}
}

func sendError(ctx context.Context, errs chan error, err error) bool {
	select {
	case errs <- err:
		return true
	case <-ctx.Done():
		return false
	}
}

// TEMP DEBUG: remove after chat error diagnosis is complete.
func (s *EinoChatService) logChatDebugError(ctx context.Context, event string, err error) {
	if err == nil || s == nil || s.logger == nil {
		return
	}
	s.logger.ErrorContext(ctx, event, slog.Any("error", err))
}
