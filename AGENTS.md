# 1zTrip (简旅)

## Overview

1zTrip (简旅) is an AI-assisted travel planner with Flutter Android and Web clients, a Go Gin backend, and Eino-based agent capabilities.

## Current Technology Stack

- Clients: Flutter Android in `app/`, standalone HTML/CSS/JavaScript in `web/`.
- Backend & Server: Go 1.25.5, Gin, GORM, PostgreSQL, Redis in `server/`
- Agent Framework: CloudWeGo Eino and Eino MCP tooling
- API Documentation: Swagger generated under `server/docs/swagger/`
- External tools: QWeather, optional 12306, RollingGo, VariFlight, and AMap MCP services

## Project Structure

```text
app/                    # Flutter Android client
web/                    # Browser client
server/                 # Go Gin backend and Eino agent service
server/cmd/server/      # Server entrypoint
server/mcp/12306/       # Locked Node dependencies for the local 12306 MCP
server/internal/        # Server application code
server/docs/swagger/    # Generated Swagger artifacts
scripts/                # Repository setup scripts
docs/                   # Project documentation maintained by hand
images/                 # Shared image assets
compose.yaml            # Server deployment compose file
```

Do not hand-edit generated Swagger artifacts in `server/docs/swagger/`. Update Swagger annotations in server code and regenerate them with the server Swagger script.

Whenever a backend HTTP API is added, removed, or changed, update the Swagger source annotations and any required `server/internal/api/apidoc` DTOs in the same change, then run `cd server; .\scripts\swagger.ps1` so `server/docs/swagger/` stays in sync.

## Documentation

Read the relevant document when a task calls for it:

- [Current progress](docs/current-progress.md) — check which features use the backend and which still use local or mock data.
- [Server structure](docs/server-structure.md) — locate Go packages, request handlers, and async planning components.
- [Chat API](docs/chat-api.md) — integrate authentication, chat, streaming, conversations, and async tasks.
- [API error codes](docs/error-codes.md) — look up an error message, its HTTP status, or the expected response envelope.
- [Ticket planning](docs/agent-ticket-planning.md) — understand route constraints, ticket tools, and live inventory handling.
- [Dynamic skill routing](docs/dynamic-skill-routing.md) — configure the loader or diagnose skill selection and fallback.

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

Install 12306 MCP with `npm ci --prefix mcp/12306` from `server/`. The MCP project's `.npmrc` stores the install cache in `server/.npm-cache/` when run from there. Use Node.js 24 to match the Docker runtime. Keep its package lock in Git. Start the backend from `server/` so it can find the installed entry point. The Docker build installs the same dependencies.

For the Flutter client:

```bash
cd app
flutter pub get
flutter run
```

The app defaults `API_BASE_URL` to `http://10.0.2.2:18080` for Android emulator use. Override it with `--dart-define=API_BASE_URL=...` when needed.

Run `go run .` from `server/` and open `/web/` on the API port for the full Web client. Run `go run ./cmd/web` from the same directory for the independent preview on `WEB_PORT`.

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

- Keep project exploration, reviews, and design discussions read-only. Edit project files only when the user explicitly requests changes, and stay within the requested scope.
- Use Go Gin for HTTP APIs in `server/`.
- Use GORM for database CRUD in `server/`.
- Do not use raw SQL in handlers.
- Do not use `database/sql` directly for CRUD operations. It is acceptable only for low-level configuration or connection lifecycle work behind the database package.
- Keep newly written code comments in English. Existing Chinese comments may remain.
- Keep handler-facing JSON APIs inside the custom response envelope unless the endpoint is explicitly OpenAI-compatible chat success output.
- Preserve graceful degradation for optional Redis and optional MCP integrations.
- Return provider failures as tool errors so the Agent can continue. Keep HTTP requests cancellable and avoid SDK helpers that call `log.Fatal` or `os.Exit` during a tool call. The QWeather tools use the SDK to sign requests and handle HTTP errors in Go.
- Use a separate credential for each remote MCP provider. Keep credentials out of git, client configuration, and logs.
- Do not make Agent tools invent live travel inventory. When live data is missing, stale, or inconsistent, expose uncertainty in the answer.

## Journey Planning Rules

- Keep ticket-provider adapters separate from route assembly, connection validation, and ranking. Label simulated fares and schedules wherever they are displayed.
- Treat a selected transfer city as required for connecting results and show direct results separately. For Web journey planning, every connection city must have its city center within or on the selected polygon. Terminal locations are used independently to estimate ground transfers. Use major hubs to shortlist candidates and rank viable results by actual quoted cost and elapsed time.
- Include local ground travel and boarding buffers in air–rail connections. Preserve the selected order and departure date for each sightseeing leg. Store saved itineraries independently from ticket searches and booking availability.

## Web Agent Workflows

### Current implementation

- Ordinary chat streams through `POST /agent/v1/chat/completions` and uses conversation history. The itinerary chat, city planner, and route comparison call `POST /agent/workspaces/{id}/assist` with different instructions on a shared Eino ADK ReAct agent and tool catalog.
- City planning sends the selected stop and its form values. The server applies a proposed change to that stop in the review. Manual edits use the workspace save endpoint.
- Route search runs through `POST /agent/journeys/search`. Go queries the actual ticket providers, filters connection cities and times, validates connections, and ranks the offers. The optional Agent compares the returned candidates after the search. The historical async planning endpoints are a separate flow.
- The itinerary assistant receives the selected user-owned workspace and stages proposals for review. The confirmation endpoint checks the reviewed token and saved revision, then applies the rolling limit of five effective Agent writes per user per two minutes in PostgreSQL.

### Direction for future changes

- Keep ReAct for open-ended conversation. Give each entry point a scoped skill set and a tool allowlist. Enforce which itinerary fields a proposal can change on the server.
- For city planning, start with a structured workflow that links arrival and departure terminals, lodging candidates, daily activities, and local travel times. Compare feasible combinations and validate check-in, time windows, budget, and boarding buffers in Go.
- Use bounded Plan-and-Execute when a result changes what needs to be searched or planned next. Examples include a sold-out hotel requiring a different lodging area and day order, or an earlier train requiring a different final day. Run replanning on the affected steps and return the draft for review.
- Keep route candidate generation and hard constraints in Go. Give the optional comparison Agent access to the verified offers and the user's preferences.

## Dynamic Skill Routing

- When enabled, try the reusable MCP loader first, then fall back to the LLM router and finally to normal chat. Keep keyword matching out of this path.
- Accept only registered Eino skill names and load their embedded content. Keep the TypeSafe API key on the server and out of logs.
- When changing routing, test skill mapping, prompt loading, and fallback behavior.

## Frontend Rules

- The mobile client lives in `app/` and the Web client in `web/`. Preserve the 简旅 travel theme across both.
- Apply `de-slop` when building or revising Web pages. Check desktop and mobile layouts, remove decorative labels and repeated fine print, and keep essential instructions and status text readable.
- Keep map planning controls in the order users need them. Use readable labels for city roles, departure dates, and ticket source status.
- Keep Flutter UI consistent with the MiSans font and existing route structure.
- Prefer existing providers, services, route helpers, toast/error helpers, and widgets before adding new patterns.
- Keep user-facing errors short and understandable; log detailed diagnostics through the existing app error path.
- Treat current mock travel content and local async-task drawer state as temporary product state unless a backend API exists.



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
