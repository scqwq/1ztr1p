# 1zTrip (简旅)

## Overview

1zTrip, Chinese name 简旅, is an AI-assisted travel planning project. The repository is a monorepo with a Flutter Android client, a Go Gin backend, and Eino-based agent capabilities.

## Current Technology Stack

- Frontend & Client: Flutter Android in `app/`
- Backend & Server: Go 1.25.5, Gin, GORM, PostgreSQL, Redis in `server/`
- Agent Framework: CloudWeGo Eino and Eino MCP tooling
- API Documentation: Swagger generated under `server/docs/swagger/`
- External tools: QWeather, optional 12306 MCP, optional ModelScope MCP services

## Project Structure

```text
app/                    # Flutter Android client
server/                 # Go Gin backend and Eino agent service
server/cmd/server/      # Server entrypoint
server/internal/        # Server application code
server/docs/swagger/    # Generated Swagger artifacts
scripts/                # Repository setup scripts
docs/                   # Project documentation maintained by hand
images/                 # Shared image assets
compose.yaml            # Server deployment compose file
```

Do not hand-edit generated Swagger artifacts in `server/docs/swagger/`. Update Swagger annotations in server code and regenerate them with the server Swagger script.

Whenever a backend HTTP API is added, removed, or changed, update the Swagger source annotations and any required `server/internal/api/apidoc` DTOs in the same change, then run `cd server; .\scripts\swagger.ps1` so `server/docs/swagger/` stays in sync.

## Current Product and Engineering State

The backend currently supports:

- JWT registration, login, refresh, and logout.
- OpenAI-compatible chat at `/v1/chat/completions` and `/agent/v1/chat/completions`.
- Multipart image upload for chat requests.
- Conversation memory backed by PostgreSQL and Redis cache helpers.
- Conversation listing, history lookup, deletion, and rename APIs under `/agent/conversations`.
- Async chat/planning tasks at `/async` and `/agent/v1/chat/completions/async`, including task snapshots and planning graph data.
- GenUI/A2UI streaming chat at `/agent/v1/chat/completions/genui`.
- Redis-backed fixed-window user rate limiting, with graceful degradation when Redis is unavailable.
- Swagger UI when enabled or when Gin is not in release mode.
- Agent tools for city search, weather, weather forecast, ticket planning, MCP tools, tool-result caching, panic safety, and tool error observations.

The Flutter client currently supports:

- Login and guarded routing with token persistence.
- Trip home, destination search, chat, async planning, message center, notification settings, profile, and explore map screens.
- MiSans typography and current 简旅 branding.
- Streaming chat consumption with `conversation_id` handling.
- Async planning task submission, polling, graph rendering, local drawer task management, and local notification/message center recording.
- Real map tiles through `flutter_map`, geolocation fallback handling, and local mock travel content.

Some app surfaces still use mock or local-session data. See `docs/current-progress.md` before presenting a feature as fully backend-persisted.

## Quick Start

For the server:

```bash
cd server
go mod tidy
go run .
```

The server reads `.env` from the repository root or current directory. Required values include `OPENAI_API_KEY`, `POSTGRES_DSN`, and `JWT_SECRET`. `REDIS_URL` is optional for cache and rate limiting. `SERVER_PORT` defaults from configuration and can also be overridden with `go run . -port 18080`.

For the Flutter client:

```bash
cd app
flutter pub get
flutter run
```

The app defaults `API_BASE_URL` to `http://10.0.2.2:18080` for Android emulator use. Override it with `--dart-define=API_BASE_URL=...` when needed.

## Common Validation Commands

Run focused checks for the area you changed:

```bash
cd server
go test ./...
```

```bash
cd app
flutter analyze
flutter test
```

Regenerate Swagger after changing API annotations:

```powershell
cd server
.\scripts\swagger.ps1
```

## Backend Rules

- Use Go Gin for HTTP APIs in `server/`.
- Use GORM for database CRUD in `server/`.
- Do not use raw SQL in handlers.
- Do not use `database/sql` directly for CRUD operations. It is acceptable only for low-level configuration or connection lifecycle work behind the database package.
- Keep newly written code comments in English. Existing Chinese comments may remain.
- Keep handler-facing JSON APIs inside the custom response envelope unless the endpoint is explicitly OpenAI-compatible chat success output.
- Preserve graceful degradation for optional Redis and optional MCP integrations.
- Do not make Agent tools invent live travel inventory. When live data is missing, stale, or inconsistent, expose uncertainty in the answer.

## Dynamic Skill Routing

The chat service can optionally use the external `dynamic-skill-loader` MCP
server and TypeSafe Jev to select an Eino skill before the response model runs.
It is an optimization and must never make a user chat request unavailable.

The runtime path is:

```text
user request
  -> dynamic-skill-loader MCP `retrieve_skills` (TypeSafe Jev ranks local SKILL.md metadata)
  -> validate returned Eino skill names against the 1zTrip registry
  -> load the selected embedded Eino SKILL.md content into the system prompt
  -> agent tools and final chat-model response
```

The loader process is created and initialized once when `EinoChatService` is
constructed, then reused by requests and closed with the chat service. It is
the preferred router when enabled. If it is disabled, cannot start, has no
`TYPESAFE_API_KEY`, times out, returns malformed content, or returns an unknown
skill, log the condition and use the existing LLM skill/reference router. If
that router also fails, retain the normal-chat default route. Do not add a
local keyword/substring router before either route; negation and context make
that approach unsafe for travel requests.

Configuration is in the repository `.env` (see `.env.example`):

```dotenv
DYNAMIC_SKILL_LOADER_ENABLED=false
TYPESAFE_API_KEY=""
DYNAMIC_SKILL_LOADER_COMMAND="uvx"
DYNAMIC_SKILL_LOADER_ARGS="dynamic-skill-loader"
DYNAMIC_SKILL_LOADER_SKILLS_DIR="./internal/agent/skills/eino/skills"
DYNAMIC_SKILL_LOADER_TIMEOUT_MS=1200
DYNAMIC_SKILL_LOADER_TOP_K=1
```

`TYPESAFE_API_KEY` is server-only: it is inherited by the loader subprocess
and must not appear in Flutter configuration, client responses, or logs. The
default relative skill directory assumes the backend is started from `server/`;
set an absolute path when using another working directory. `uvx` must be
available on the server host. Keep `TOP_K=1` for the intended low-latency
single-skill path; larger values intentionally import and compose multiple
skills.

The integration lives in these locations:

- `server/internal/config/config.go`: environment parsing and defaults.
- `server/internal/agent/skills/dynamic_loader.go`: MCP lifecycle, request
  timeout, response validation, and Eino-name-to-business-skill mapping.
- `server/internal/agent/skills/router.go`: dynamic-first and LLM-fallback
  selection order.
- `server/internal/agent/skills/executor.go`: embeds the selected skill content
  in the system prompt before the agent runs.
- `server/internal/agent/chat.go`: service construction, cleanup, and prompt
  preparation for both regular and streaming chat.

When changing the Eino skill catalog, keep each `SKILL.md` front-matter `name`
aligned with the corresponding registry `EinoSkill` value. The dynamic loader
returns untrusted external data, so preserve registry validation and do not
load arbitrary returned paths. Add focused tests for loader payload parsing,
known-skill mapping, prompt import, and fallback behavior when modifying this
flow. Useful checks are `cd server; go test ./internal/agent/skills ./internal/config`.

## Frontend Rules

- Keep Flutter UI consistent with the current 简旅 brand, MiSans font, and existing route structure.
- Prefer existing providers, services, route helpers, toast/error helpers, and widgets before adding new patterns.
- Keep user-facing errors short and understandable; log detailed diagnostics through the existing app error path.
- Treat current mock travel content and local async-task drawer state as temporary product state unless a backend API exists.

## API Response Envelope

Default JSON APIs must respond with this envelope:

```json
{
  "errcode": 0,
  "errmsg": "success",
  "data": {}
}
```

Error responses must use the same envelope and set `data` to `null`:

```json
{
  "errcode": 10000,
  "errmsg": "unknown error",
  "data": null
}
```

OpenAI-compatible chat success responses are the exception. Successful responses from `/v1/chat/completions`, `/agent/v1/chat/completions`, and successful SSE streams must keep the OpenAI-compatible shape. Chat errors still use the custom `errcode` envelope. Stream errors are sent as SSE JSON payloads containing `errcode`, `errmsg`, and `data`.

## API Custom ErrCode

Current version: `1.0.0`, updated at `2026-05-21T10:30:00+08:00`.

| ErrCode | ErrMsg | Description | HTTP Status |
| --- | --- | --- | --- |
| 0 | success | 请求成功 | 200 |
| 10000 | unknown error | 未知错误 | 500 |
| 10001 | request failed | 请求失败 | 400 |
| 10002 | resource not found | 资源不存在 | 404 |
| 10003 | method not allowed | 请求方法不允许 | 405 |
| 10004 | content type not supported | Content-Type 不支持 | 415 |
| 10005 | too many requests | 请求过于频繁 | 429 |
| 10006 | operation timeout | 操作超时 | 504 |
| 20000 | unauthorized | 未登录或未认证 | 401 |
| 20001 | invalid token | Token 无效 | 401 |
| 20002 | token expired | Token 已过期 | 401 |
| 20003 | permission denied | 没有访问权限 | 403 |
| 20004 | invalid username or password | 用户名或密码错误 | 401 |
| 20005 | account disabled | 账号已被禁用 | 403 |
| 20006 | user not found | 用户不存在 | 404 |
| 30000 | invalid request parameter | 请求参数错误 | 400 |
| 30001 | missing required parameter | 缺少必要参数 | 400 |
| 30002 | invalid parameter format | 参数格式错误 | 400 |
| 30003 | invalid json body | JSON 请求体格式错误 | 400 |
| 30004 | invalid uuid | UUID 格式错误 | 400 |
| 30005 | invalid pagination parameter | 分页参数错误 | 400 |
| 30006 | invalid time range | 时间范围错误 | 400 |
| 40000 | business error | 通用业务错误 | 400 |
| 40001 | conversation not found | 对话不存在 | 404 |
| 40002 | conversation access denied | 无权访问该对话 | 403 |
| 40003 | message not found | 消息不存在 | 404 |
| 40004 | message content is empty | 消息内容为空 | 400 |
| 40005 | conversation already deleted | 对话已被删除 | 410 |
| 40006 | conversation title too long | 对话标题过长 | 400 |
| 40007 | unsupported message type | 不支持的消息类型 | 400 |
| 40008 | tool call not found | 工具调用记录不存在 | 404 |
| 40009 | agent response failed | Agent 响应失败 | 500 |
| 40010 | agent is busy | Agent 当前正忙 | 409 |
| 50000 | internal server error | 服务端内部错误 | 500 |
| 50001 | database error | 数据库错误 | 500 |
| 50002 | database query failed | 数据库查询失败 | 500 |
| 50003 | database insert failed | 数据库插入失败 | 500 |
| 50004 | database update failed | 数据库更新失败 | 500 |
| 60000 | third party service error | 第三方服务错误 | 502 |
| 60001 | llm service error | 大模型服务错误 | 502 |
| 60002 | llm service timeout | 大模型服务超时 | 504 |

The live catalog is also exposed by `GET /errcode`.

## Git Rules

When changes can be recognized as a checkpoint, create a commit.

Use original `git` commands for source control.

### Inspect and Think Twice Before Commit

Before making a new commit, inspect the existing commit history in two steps.

First, view normal Git history, including both human-written and AI-generated commits:

```bash
git log --oneline --decorate -20
```

Then inspect AI-generated commits through Git trailers:

```bash
git log --all --grep='^AI-Generated: True$' --format='commit %h %ad %an %s%n%(trailers:only)%n---' --date=short
```

Use the trailer output to understand previous AI tasks, models, decisions, and limitations before creating a new commit.

### Git Commit Format

Every git commit message must follow this format:

```text
<type>(<scope>): <summary>

<Body: Describe the background and motivation behind this change>

Agent-Task: <Original task description or task ID>
Agent-Model: <The model used>
Agent-Decision: <Key design decisions and reasons>
Agent-Limitation: <Known limitations or follow-up TODO items>
AI-Generated: True
```

The fields prefixed with `Agent-` are for AI-generated change tracking. The rest is for human reading.

`AI-Generated` must be `True`.
