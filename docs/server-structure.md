# Server 项目结构

本文档描述当前 `server/` 的真实结构。旧版设计中的 `service/`、`repository/`、`pkg/`、`deployments/` 目录目前不存在，不应作为新代码落点。

## 目录概览

```text
server/
├── cmd/
│   └── server/
│       ├── main.go          # 服务端主入口
│       └── swagger.go       # Swagger 元信息
├── docs/
│   └── swagger/             # swag 生成的 docs.go/json/yaml
├── internal/
│   ├── agent/               # Eino chat、GenUI、prompt、memory、tools
│   ├── api/                 # Gin router、handlers、response envelope、Swagger annotations
│   ├── app/                 # 应用启动、依赖组装、优雅退出
│   ├── asyncjob/            # 异步 Agent 任务管理与 graph 生成
│   ├── auth/                # JWT 与用户认证服务
│   ├── config/              # .env 配置加载与结构化配置
│   ├── constants/           # errcode catalog 与 HTTP 状态映射
│   ├── database/            # Postgres、Redis、缓存、限流实现
│   ├── logging/             # slog 与文件日志配置
│   ├── middleware/          # CORS、auth、logging、rate limit、recovery
│   └── model/               # GORM model 与 API DTO
├── scripts/
│   ├── cleanup_message_history.go
│   ├── migrate_message_seq.go
│   └── swagger.ps1          # Swagger 生成脚本
├── Dockerfile
├── go.mod
├── go.sum
├── main.go                  # 兼容入口，调用 internal/app
├── README.md
└── tools.go                 # swag CLI 工具依赖锚点
```

## 运行时组成

- `internal/app` 负责加载配置、初始化日志、连接 PostgreSQL/Redis、创建 Eino ChatService 与 GenUI 服务、装配 Gin router，并处理优雅退出。
- PostgreSQL 是必需依赖，当前通过 GORM 自动迁移 `User`、`Conversation`、`Message`、`ToolCall`。
- Redis 是可选依赖，用于工具结果缓存、会话缓存辅助和用户限流。Redis 不可用时服务会继续启动，但相关缓存/限流能力会降级。
- `.env` 会从仓库根目录或当前目录加载。必需配置包括 `POSTGRES_DSN`、`JWT_SECRET`、`MODEL_CONFIG_ENCRYPTION_KEY`。`internal/usermodel` 负责按账号保存模型配置、加密密钥并校验请求目标。
- `SERVER_PORT` 决定默认监听端口，也可以通过 `go run . -port 18080` 覆盖。
- Swagger UI 在 `ENABLE_SWAGGER=true` 或 Gin 非 release 模式时通过 `/swagger/*any` 暴露。

## API 分层

- `internal/api/router.go` 注册系统、认证、chat、agent、conversation、async 和 GenUI 路由。
- `internal/api/handler` 放置 HTTP handler。handler 应只做请求解析、认证上下文读取、响应组织和错误映射，数据库 CRUD 使用 GORM 或封装服务。
- `internal/api/response` 是默认 JSON API 的统一 envelope 出口。
- `internal/api/apidoc` 只承载 Swagger 注解和文档类型引用。

## Agent 与工具

- `internal/agent/chat.go` 提供主 ChatService，兼容 OpenAI-style request/response 与 streaming，并在启用时优先通过 dynamic-skill-loader 路由和导入 Skill。
- `internal/agent/prompt.go` 根据用户内容选择 prompt profile，包括默认旅行助手、轻量回答、便宜车票规划。
- `internal/agent/memory` 管理会话上下文、历史消息、工具调用记录和缓存回放。
- `internal/journey/windows.go` 校验分程钟点、跨日与卧铺类别，`stopover.go` 处理明确的城市停留条件。
- `internal/journey/route_policy.go` 合并交通段偏好和自然语言条件。`internal/api/handler/ticket_summary.go` 从本轮已核实的选项生成路线摘要。
- `internal/journey/live.go` 管理票源调用预算和并发，`variflight.go` 解析飞常准报价，`planner.go` 负责去重、换乘和排序。`pages.go` 按用户缓存五分钟的分类结果。普通查询、路线助手和全程查询在 HTTP 返回前发布快照。
- `internal/agent/tools` 包含本地工具、车票规划、12306 MCP、外部 MCP 接入、工具缓存、panic safety 和工具错误 observation 包装。
- 飞常准和高德直接连接各自的官方 MCP。RollingGo 酒店与景点门票复用连接，按来源和工具名分别授权。旧航班连接停用，飞常准独立供价。可选服务缺少配置时会跳过，初始化失败时会记录状态。

## 异步规划

- `internal/asyncjob.Manager` 以内存 map 管理异步任务，默认超时 10 分钟、最大 512 个任务、并发 16。
- `POST /async` 和 `POST /agent/v1/chat/completions/async` 会创建任务并返回 snapshot。
- `GET /async?id=...` 和 `GET /async/:async_id` 会返回任务状态、chunks、结果、错误和 `graph`。
- `graph` 由服务端从任务状态、工具 chunk 和最终文本中推导，前端用于展示 Agent 执行节点图。

## Swagger

Swagger 注解位于 handler 和 `internal/api/apidoc` 相关代码中。生成产物位于 `server/docs/swagger/`，不要手动改。

```powershell
cd server
.\scripts\swagger.ps1
```

生成后可在本地服务 `/swagger/index.html` 查看。
