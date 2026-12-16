# 1zTrip (简旅)

## Overview

1zTrip (简旅) is an AI-assisted travel planner with Flutter Android and Web clients, a Go Gin backend, and Eino-based agent capabilities.

## Current Technology Stack

- Clients: Flutter Android in `app/`, standalone HTML/CSS/JavaScript in `web/`.
- Backend & Server: Go 1.25.5, Gin, GORM, PostgreSQL, Redis in `server/`
- Agent Framework: CloudWeGo Eino and Eino MCP tooling
- API Documentation: Swagger generated under `server/docs/swagger/`
- External tools: QWeather, 12306 for rail, VariFlight for flights, RollingGo Hotel for lodging and attraction admissions, and AMap for places and transfers.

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
compose.dependencies.yaml # PostgreSQL and Redis for single-host deployment
tripctl                 # Initialize, start, stop and update a server deployment
```

Do not hand-edit generated Swagger artifacts in `server/docs/swagger/`. Update Swagger annotations in server code and regenerate them with the server Swagger script.

Whenever a backend HTTP API is added, removed, or changed, update the Swagger source annotations and any required `server/internal/api/apidoc` DTOs in the same change, then run `cd server; .\scripts\swagger.ps1` so `server/docs/swagger/` stays in sync.

## Documentation

Read the relevant document when a task calls for it:

- [Current progress](docs/current-progress.md) — check which features use the backend and which still use local or mock data.
- [Server deployment](docs/deployment.md) — initialize dependencies, release with Actions and grant site ownership.
- [Server structure](docs/server-structure.md) — locate Go packages, request handlers, and async planning components.
- [Chat API](docs/chat-api.md) — integrate authentication, chat, streaming, conversations, and async tasks.
- [API error codes](docs/error-codes.md) — look up an error message, its HTTP status, or the expected response envelope.
- [Ticket planning](docs/agent-ticket-planning.md) — understand route constraints, ticket tools, and live inventory handling.
- [Ticket result pages](docs/chat-api.md#ticket-result-pages) — check snapshot ownership, category keys, expiry and search statistics.
- [City and airport data](server/internal/journey/DATA.md) — verify airport assignments, metropolitan codes and data sources.
- [Dynamic skill routing](docs/dynamic-skill-routing.md) — configure the loader or diagnose skill selection and fallback.

## Current Product and Engineering State

The backend currently supports:

- JWT login, refresh, and logout. Public registration is off by default. The site owner issues single-use invites valid for six hours. Web and Flutter send a password confirmation when registering.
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

The server reads `.env` from the repository root or current directory. Set `POSTGRES_DSN`, `JWT_SECRET`, and a 32-byte hex `MODEL_CONFIG_ENCRYPTION_KEY`. Users configure their own model, public HTTPS Base URL, and API key in Web or Android. The user-model transport checks the actual destination at dial time. `REDIS_URL` enables cache and rate limiting. `SERVER_PORT` can also be overridden with `go run . -port 18080`.

Install 12306 MCP with `npm ci --prefix mcp/12306` from `server/`. The MCP project's `.npmrc` stores the install cache in `server/.npm-cache/` when run from there. Use Node.js 24 to match the Docker runtime. Keep its package lock in Git. The MCP entry point resolves from the repository root or `server/`. The Docker build installs the same dependencies.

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

For Web route UI changes, run `node --test web/tests/*.test.mjs` from the repository root. For Web Agent changes, run the focused regression suite from `server/`:

```powershell
go test -count=1 ./internal/agent/skills ./internal/agent/tools ./internal/journey ./internal/api/handler
```

For changes to search concurrency or candidate limits, run the race detector and the simulated transfer benchmark from `server/`. On Windows, if the race binary fails at startup with `0xc0000139`, add `-ldflags=-linkmode=external` to the race command with a working MinGW compiler.

```powershell
go test -race -count=1 ./internal/journey ./internal/agent/tools ./internal/agent/skills ./internal/api/handler
go test -run '^$' -bench '^BenchmarkTransferPipeline$' -benchtime=10x -benchmem ./internal/journey
```

Set `TEST_POSTGRES_DSN` to an isolated PostgreSQL database for ownership, proposal confirmation and write-limit tests. The test helper falls back to `POSTGRES_DSN` and skips database tests if both are empty.

Live checks are opt-in and call configured external services. Report live measurements separately from fixture results.

- `LIVE_JOURNEY_INTEGRATION=1` enables `TestLiveJourneySources`. With it enabled, add `LIVE_JOURNEY_MATRIX=1` for six direct routes or `LIVE_JOURNEY_TRANSFER=1` for Beijing via Changsha to Nanning with station lookup.
- `LIVE_OVERNIGHT_DATE=YYYY-MM-DD` enables `TestLiveOvernightStay` with a real model, 12306 and station lookup. Use a date with both travel days on sale. Run `TestOvernightSleeperPhrases` for deterministic fixture coverage.
- `LIVE_ROUTE_PRIORITY=1` enables `TestLiveRoutePriority` for a form-first and language-first comparison with the configured model and live ticket services.
- `LIVE_WORKSPACE_AGENTS=1` enables `TestLiveWorkspaceAgents` for route constraints and city planning.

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

- VariFlight is the sole flight source. Legacy RollingGo Flight URL and key never activate a client. RollingGo Hotel shares one client for lodging and admissions. Use dated admission inventory only when relevant.
- Use city codes for VariFlight queries and physical airport codes for terminal checks. Verify ambiguous names by region and position. Keep cities without a verified airport available for rail. Run `TestCatalogCoverage` after editing the embedded catalogs.
- Filter inventory and seat preferences before choosing the cheapest eligible quote for each ride. Deduplicate by mode, service number, both terminal codes and both timestamps. Preserve the display ID and distinct station pairs for the same train.
- Keep ticket-provider adapters separate from route assembly, connection validation, and ranking. Use live sources only in production. Keep simulated fares and schedules confined to tests.
- Treat a selected transfer city as required for connecting results and show direct results separately. For Web journey planning, every connection city must have its city center within or on the selected polygon. Terminal locations are used independently to estimate ground transfers. Use major hubs to shortlist candidates and rank viable results by actual quoted cost and elapsed time.
- Keep ordinary connections within six hours. Only an explicit extended stay at a required city may use up to 24 hours. Keep independent visits separate. Validate each ordered ride window, next-day arrival and seat class in the planner and the offer checker. Filter berth categories before selecting the cheapest quote.
- Include local ground travel and boarding buffers in air–rail connections. Preserve the selected order and departure date for each sightseeing leg. Store saved itineraries independently from ticket searches and booking availability.

### Search budgets and result pages

- [planner.go](server/internal/journey/planner.go) starts with six hubs and can expand once to twelve. Reuse quotes by city pair and date. Keep both modes and late departures when sampling. Report partial results through `stats.limited` when resource limits apply. Never relax the user's constraints to fill a page.
- [live.go](server/internal/journey/live.go) limits ticket MCP concurrency to four calls per request and twelve per process. A single search allows 60 calls. [context.go](server/internal/journey/context.go) divides a 72-call budget across up to twelve itinerary segments. Keep each segment's budget independent.
- [pages.go](server/internal/journey/pages.go) groups the ranked results by all legs before trimming compatibility previews. Keep `options` to ten recommendations and pass only compact offers to the Agent. Publish snapshots for ordinary search, route assistance and each segment in `all` mode.
- `POST /agent/journeys/search/page` reads ten offers per page without calling providers or models. Check the authenticated owner and expiry. Snapshots last up to five minutes, with limits of 16 per owner and 96 per process. Cover these paths in [pages_test.go](server/internal/journey/pages_test.go) and [journey_page_test.go](server/internal/api/handler/journey_page_test.go).

## Web Agent Workflows

The server builds independent Eino ReAct configurations in `server/internal/agent/chat.go`. Enforce permissions in the tool catalog and skill registry, and select task data in Go. The three modes share model clients, the itinerary store, and the Go journey planner. See [Web planning contracts](docs/chat-api.md#web-itinerary-workspaces) and [ticket rules](docs/agent-ticket-planning.md).

Tool numbers follow the Web planning contract. 1–3 are `city-search`, `get-weather` and `weather-forecast`. 4–7 are `write_plan`, `search_direct_tickets`, `find_split_ticket_plans` and `validate_ticket_plan`. 8–10 are `propose_journey`, `genui_tool` and `json-output`. Groups 11–15 are 12306, VariFlight, reserved (RollingGo Flight disabled), RollingGo Hotel (14a lodging, 14b attraction admissions) and AMap. Enforce provider and exact name before catalog deduplication. Never send orders or traveler data. City tools 16–17 are `propose_visit_changes` and `estimate_local_travel`.

Skills 1–5 are `travel-general-chat`, `travel-trip-planning`, `travel-hotel-selection`, `travel-transport-compare` and `travel-ticket-query`, respectively.

| Entry | Runtime tools and skills | Context and effects |
| --- | --- | --- |
| Chat | Skills 1–5. Tools 1–7 and connected MCP groups 11, 12, 14a, 14b and 15. Workspace chat adds 8. Ordinary chat supports 9 and the JSON endpoint uses 10. | Stream ordinary conversations with conversation memory. Workspace chat receives the selected itinerary or a new draft and up to eight recent Web messages. Use `propose_journey` to stage a preview. |
| City | Skills 2–3. Tools 1–3, lodging, admission and selected map queries (14a, 14b, 15), `propose_visit_changes` and `estimate_local_travel`. | Only the selected visit and its adjacent terminal and time constraints. Validate the draft in Go and retry once on conflict. Preserve unaffected days and travel bookings. |
| Route | Skills 4–5. Tools 1–7 and selected AMap queries (15). The planner owns normal provider calls to 11 and 12. | Bind to one segment and its selected quote. Include adjacent lodging only on request. Refine constraints before searching. Only the user selects and saves a quote. |

- For workspace calls, filter by authenticated owner and itinerary ID before constructing prompts. Never grant a model a generic database or confirmation tool. Never inject the other visits, conversation history, or raw ticket inventory into a specialist request.
- Pending proposals are process-local for one hour. Use the reviewed token, base revision and account transaction for confirmation. Keep the five effective Agent writes per rolling two minutes across all journeys. Reject stale writes and keep pending proposals on rate limits.
- Keep `POST /agent/journeys/search` and the multi-segment `all` mode model-free. Share Go constraints and ranking with tools 5–7. Distinguish travel stays from ordinary connections. Limit ordinary connections to two and broaden the city shortlist at most once without relaxing hard constraints.
- The initial release uses rule-based checks and bounded local repair. A separate Plan-and-Execute coordinator remains optional for future complex tasks. The older async task endpoints are separate from these Web flows.

### Where to change Agent behavior

- **Permissions** — Update [tool selection](server/internal/agent/tools/scopes.go) and [skill routing](server/internal/agent/skills/router.go) together. Check the provider and tool name for each remote capability. A single MCP server may expose both hotel and ticket tools. Cover the effective lists and fallback paths in `TestRuntimeToolPermissions` and `TestRestrictedDynamicAndFallback`.
- **Context** — Build specialist inputs in [context.go](server/internal/journey/context.go). Use the visit ID for each stay, including repeat visits to the same city. An inbound segment uses the destination visit ID, and the final return uses `return`. Keep times in Beijing time at minute precision.
- **City planning** — [planning.go](server/internal/api/handler/planning.go) runs the workflow and [visit_check.go](server/internal/journey/visit_check.go) checks the proposed schedule. Keep unresolved hard conflicts out of the confirmation flow. Surface estimated travel times and missing cost or opening-hour data to the user.
- **Route preferences** — [route_policy.go](server/internal/journey/route_policy.go) applies language overrides by default. Respect explicitly changed controls when respect_form is enabled, including intentional false values. Preserve segment endpoints, itinerary bounds and safety checks. Render only verified offers from this search and apply changes to the form on request.
- **Route planning** — [session.go](server/internal/journey/session.go) binds model calls to one search. [planner.go](server/internal/journey/planner.go) generates candidates and [rules.go](server/internal/journey/rules.go) validates them. Recheck tool and Web parity in `TestWebAndAgentSharePlanner` when changing constraints or ranking.

## Dynamic Skill Routing

- When enabled, try the reusable MCP loader first, then fall back to the scoped LLM router and finally to the active role’s default skill (general chat, trip planning or transport comparison). Keep keyword matching out of this path.
- Accept only registered Eino skill names and load their embedded content. Keep the TypeSafe API key on the server and out of logs.
- When changing routing, test skill mapping, prompt loading, and fallback behavior.

## Frontend Rules

- The mobile client lives in `app/` and the Web client in `web/`. Preserve the 简旅 travel theme across both.
- Apply `de-slop` when building or revising Web pages. Check desktop and mobile layouts, remove decorative labels and repeated fine print, and keep essential instructions and status text readable.
- Keep map planning controls in the order users need them. Use readable labels for city roles, departure dates, and ticket source status.
- In [journeys.js](web/journeys.js), use `counts` for category totals and keep each category's page independent. Reuse the segment snapshot when expanding the three-offer summary. Clear results when inputs change and prompt for a new search after expiry. Verify that saving one segment keeps the other segments accessible.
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
