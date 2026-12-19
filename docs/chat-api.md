# Chat and Agent API

本文档记录当前服务端主要对话、Agent、异步任务和会话接口。默认 JSON API 使用简旅 envelope；OpenAI-compatible chat 成功响应保持 OpenAI 形状。

## Response Shapes

默认 JSON 成功响应：

```json
{
  "errcode": 0,
  "errmsg": "success",
  "data": {}
}
```

默认 JSON 错误响应：

```json
{
  "errcode": 10000,
  "errmsg": "unknown error",
  "data": null
}
```

以下成功响应例外，必须保持 OpenAI-compatible 形状：

- `POST /v1/chat/completions`
- `POST /agent/v1/chat/completions`
- 成功的 `text/event-stream` chat stream

Chat 错误仍使用简旅 envelope。Stream 错误会作为 SSE JSON payload 发送，字段仍为 `errcode`、`errmsg`、`data`。

## Authentication

登录和注册可以在未登录时调用。获取当前注册开关用 `GET /auth/registration`，返回 `data.public_registration_enabled`。普通注册默认关闭，启用时使用下面的请求。命令行示例使用本地 Go 开发端口和项目的客户端标记。

```bash
curl http://localhost:18080/auth/register \
  -A "1zTrip CLI" \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","password":"secret","confirm_password":"secret"}'
```

内测用户使用 `POST /auth/register/invite`。它与普通注册共用账号和密码校验，并额外接收 `invite_code`。

```bash
curl http://localhost:18080/auth/register/invite \
  -A "1zTrip CLI" \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","password":"secret","confirm_password":"secret","invite_code":"<邀请码>"}'
```

站主可调用 `POST /admin/invites` 取得 `data.code` 和 `data.expires_at`。新邀请码有效期为 6 小时，成功创建一个账号后失效。创建账号失败时保留邀请码，已发出的邀请码继续按原到期时间处理。

```bash
curl http://localhost:18080/auth/login \
  -A "1zTrip CLI" \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","password":"secret"}'
```

成功后 `data.token` 是 JWT。后续受保护接口使用：

```text
Authorization: Bearer <token>
```

Token 刷新与退出：

```bash
curl -X POST http://localhost:18080/auth/refresh \
  -H "Authorization: Bearer <token>"
```

```bash
curl -X POST http://localhost:18080/auth/logout \
  -H "Authorization: Bearer <token>"
```

## Create a Chat Completion

`POST /v1/chat/completions` 和 `POST /agent/v1/chat/completions` 使用同一个 handler、认证、请求格式和 streaming 行为。当前路由都需要 Bearer token。

请求支持 `application/json` 和 `multipart/form-data`。请求体兼容 OpenAI-style fields：

- `model`: 模型名。
- `messages`: 消息数组。
- `stream`: 是否使用 SSE streaming。
- `conversation_id`: 可选。为空表示创建新会话；传入已有会话 ID 表示继续会话。

### JSON Request

```bash
curl http://localhost:18080/v1/chat/completions \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "default",
    "stream": false,
    "messages": [
      {"role": "user", "content": "Recommend a day trip in Shanghai"}
    ]
  }'
```

JSON 请求也支持 OpenAI-style multimodal content with `image_url`，包括 data URL。

成功响应会保持 OpenAI-compatible JSON，并可能带 `conversation_id`：

```json
{
  "id": "chatcmpl-...",
  "object": "chat.completion",
  "created": 1710000000,
  "model": "default",
  "choices": [
    {
      "index": 0,
      "message": {"role": "assistant", "content": "..."},
      "finish_reason": "stop"
    }
  ],
  "usage": {
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "total_tokens": 0
  },
  "conversation_id": "..."
}
```

### Streaming Request

```bash
curl http://localhost:18080/v1/chat/completions \
  -N \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -d '{
    "model": "default",
    "stream": true,
    "messages": [
      {"role": "user", "content": "Plan a relaxed weekend in Hangzhou"}
    ]
  }'
```

Streaming responses are OpenAI-compatible SSE streams:

- The server sends heartbeat comments while waiting on slow Agent or tool output.
- New conversation IDs may be exposed by the `X-Conversation-Id` response header and by stream chunks that include `conversation_id`.
- Upstream or Agent errors are reported as SSE JSON payloads with `errcode`, `errmsg`, and `data`.
- Successful streams end with a final chunk followed by `data: [DONE]`.

### Multipart Image Upload

Use multipart when the client uploads local image files. `messages` uses the same JSON array shape as the JSON API. Uploaded files must use repeated `images` fields. The server appends uploaded images to the last `user` message in upload order.

```bash
curl http://localhost:18080/v1/chat/completions \
  -H "Authorization: Bearer <token>" \
  -F 'model=default' \
  -F 'messages=[{"role":"user","content":"What travel details are visible in this image?"}]' \
  -F 'images=@./photo.jpg;type=image/jpeg'
```

Streaming works the same way:

```bash
curl http://localhost:18080/v1/chat/completions \
  -N \
  -H "Authorization: Bearer <token>" \
  -F 'stream=true' \
  -F 'messages=[{"role":"user","content":"Describe this place briefly"}]' \
  -F 'images=@./photo.jpg;type=image/jpeg'
```

## Async Chat Tasks

Async endpoints run the normal chat flow in the background and return task snapshots in the standard envelope.

Create an async task:

```bash
curl http://localhost:18080/async \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "default",
    "stream": false,
    "messages": [
      {"role": "user", "content": "帮我规划三天杭州行程"}
    ]
  }'
```

Equivalent agent route:

```text
POST /agent/v1/chat/completions/async
```

Query by path or query parameter:

```bash
curl http://localhost:18080/async/<async_id> \
  -H "Authorization: Bearer <token>"
```

```bash
curl "http://localhost:18080/async?id=<async_id>" \
  -H "Authorization: Bearer <token>"
```

Snapshot data contains:

- `async_id`: task ID.
- `status`: `pending`、`running`、`succeeded`、`failed`。
- `conversation_id`: created or reused conversation ID when available.
- `chunks`: text/tool chunks observed while running.
- `result`: accumulated final text.
- `graph`: server-generated Agent phase and route graph for frontend rendering.
- `presentation`: optional structured UI payload extracted from a fenced `plan_presentation` JSON block. Current schema version is `async_plan_v1`.
- `error`: task failure with `errcode` and `errmsg`.
- timestamps: `created_at`、`started_at`、`updated_at`、`completed_at`。

Ticket-planning Agents should include a structured presentation block in the final answer:

```json
{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "北京到大连车票规划",
  "summary": "推荐经南京南中转。",
  "notices": [
    {
      "title": "重要提示",
      "body": "价格与余票以官方渠道为准。",
      "tone": "warning"
    }
  ],
  "ticket_options": [
    {
      "id": "plan_a",
      "label": "方案 A：经南京南中转",
      "recommendation_level": "recommended",
      "route_summary": "北京南 -> 南京南 -> 大连北",
      "estimated_price": "约 1150-1450 元",
      "estimated_duration": "约 6 小时 45 分",
      "transfer_count": 1,
      "reliability": "高",
      "risks": ["需要复核开售日"],
      "legs": []
    }
  ],
  "timeline_sections": [],
  "source_status": {
    "live_data_available": true,
    "description": "已基于候选数据整理"
  }
}
```

If live ticket data is unavailable or unvalidated, `ticket_options` must be empty and the reason should be placed in `notices` or `source_status`.

Async task storage is currently in memory inside the server process.

## Conversation APIs

Conversation APIs live under `/agent` and require Bearer token.

```bash
curl "http://localhost:18080/agent/conversations?page=1&page_size=20" \
  -H "Authorization: Bearer <token>"
```

```bash
curl "http://localhost:18080/agent/conversations/<conversation_id>?page=1&page_size=50" \
  -H "Authorization: Bearer <token>"
```

```bash
curl -X PATCH http://localhost:18080/agent/conversations/<conversation_id> \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"杭州周末计划"}'
```

```bash
curl -X DELETE http://localhost:18080/agent/conversations/<conversation_id> \
  -H "Authorization: Bearer <token>"
```

Access control is user-scoped. Missing, invalid, or foreign conversation IDs return the custom errcode envelope.

## GenUI Streaming

`POST /agent/v1/chat/completions/genui` streams raw LLM output with A2UI tool calls as `text/event-stream`. It requires Bearer token and uses `model.GenuiChatRequest`.

Important request fields:

- `model`
- `messages`
- `conversation_id`
- `system_prompt`
- `use_tools`

This endpoint is for GenUI/A2UI transport experiments and UI generation flows. Successful streams are not wrapped in the default envelope; errors follow the stream-error JSON payload rule.

## Web itinerary workspaces

The Web client lists the signed-in user's itineraries through `GET /agent/journeys`.
Use an owned itinerary UUID or `new` for the workspace ID. All routes below require authentication.

| Method | Path | Behavior |
| --- | --- | --- |
| GET | `/agent/workspaces/{id}` | Load the saved revision and the current review, if any. |
| PUT | `/agent/workspaces/{id}` | Save a manual edit with its base revision. |
| POST | `/agent/workspaces/{id}/assist` | Ask the chat, city or route assistant about this itinerary. The proposal tool can stage a review. |
| POST | `/agent/workspaces/{id}/confirm` | Apply exactly the reviewed token and return the updated itinerary. |
| POST | `/agent/workspaces/{id}/cancel` | Discard the specified review token. |

For city form saves, pass `city_save: {"visit_id":"..."}` on `PUT`. Conflicts return HTTP 422 with the shared `VisitReview` in `data`. If the user explicitly chooses to keep the draft, retry the same revision with `city_save.allow_conflicts: true`. Structural and revision checks still apply.

The `/assist` request accepts `revision`. A mismatched saved version returns 409. The server uses the authenticated owner and itinerary ID for each lookup. A specialist never loads ordinary conversation history.

| Mode | Input | Server workflow and output |
| --- | --- | --- |
| `chat` | `message`, optional recent `history` | ReAct with the selected itinerary or `new`. `propose_journey` stages a preview. Use `visits` for sightseeing stays and `transfer_cities` for required connections by one-based destination visit index. |
| `city` | `visit_id`, optional matching `visit` form, `message` and `respect_form` | Only that stay and adjacent departure/arrival details are supplied. Returns `city_applied`, `city_locked`, `review`, and a proposal when checks pass. A failed second check leaves the previous preview untouched. |
| `route` | `segment_id`, optional `preferences`, `respect_form`, `hour_value`, `door` and `message` | The user may opt into providing adjacent lodging via `door`. The Agent can refine conditions before the shared live search. The server returns `search` with checked offers, applied constraints, warnings and diagnostic issues. |
| `all` | Saved itinerary ID | No LLM. `itinerary.segments` contains the independent search results. Only a complete set has a usable overall total. |

For city planning, `message` can refine preferences before searching. With `respect_form`, `visit.explicit_fields` locks `hotel`, `budget`, `interests`, `pace`, `earliest_out`, `late_start`, `hotel_cost`, or `local_cost`, including explicit false values. The stay bounds and confirmed lodging apply in either mode. The effective `earliest_out` is a hard HH:MM limit. Amounts are whole CNY and time allowances are minutes. The city workflow can retry once to repair a failed day or lodging choice.

Use `lodging_mode: place` for a selected map result with `hotel`, `hotel_address`, `hotel_poi` and `hotel_point`. Use `manual` for a user-supplied address or map point. Use `area` with `hotel` as the preferred area. A name with no mode is an unconfirmed hint. Hotel-to-terminal time uses a supplied duration or an estimate from the confirmed coordinates. Missing location or quotes remain unverified.

Each visit can store ordered `lodgings` with stable IDs, check-in and check-out dates (`from`, `to`), optional policy times, and costs. A missing or null `lodgings` preserves the legacy single stay. An explicit empty list clears it. `baggage` is keyed by date and supports `carry`, `store`, or `undecided`. A stored bag can refer to one lodging ID or an independent location, with separate drop-off and pickup times. Route assistance receives only the relevant adjacent endpoints and only when `door` is enabled. The city tool and workspace chat use ID-based `lodging_changes` and date-based `baggage_changes` for targeted edits. Reviews may report `terminal_by`, `leave_for_terminal_by`, `pickup_by` and `lodging_transfers`.

Activity stops can include `address` and `notes` for the expandable city timeline. Coordinates from verified places support map markers and order arrows. Unlocated stops keep their times and details and interrupt the connecting line.

City reviews check activities alongside timed baggage drop-off and pickup. A hotel move with a known duration needs a free gap within the day's usable time window. When the last activity follows a scheduled pickup, departure travel starts from the last activity.

For route assistance, `respect_form` defaults to false. Natural language can replace a conflicting preference, including the date, while retaining other values. When true, `preferences.explicit_fields` locks only fields the user selected, including explicit false values. Send an empty array for untouched defaults. The segment endpoints, departure floor and arrival deadline always apply. The model can supply a missing date.

The field names are `date`, `transport`, `order`, `hour_value`, `transfer`, `via`, `area`, `max_transfers`, `min_wait`, `max_wait`, `budget_fen`, `seats`, `earliest`, `latest`, `luggage`, `prefer_direct`, `avoid_early` and `prefer_air_rail`. The via and seats controls also cover their soft variants `preferred_via` and `preferred_seats`. The area control covers both kinds of polygon. The Markdown message and category pages use the same snapshot. Apply `search.applied` to the form only on request. Saving remains a separate workspace action.

### Ordered rides and extended stays

Route preferences and manual search accept two additional fields. Use the same names in `explicit_fields` to lock them.

- `extended_stay` requires transfer mode, one required `via` city and a single connection. The ordinary 360-minute ceiling remains in effect otherwise. For an extended stay, `min_wait` and `max_wait` bound elapsed minutes between arrival and departure, including ground travel and boarding. The ceiling and default maximum are 1440 minutes. A half-day request defaults to 240–720 minutes. For longer visits, split the trip into separate segments.
- `leg_windows` specifies an exact, ordered list of one to three rides. The four optional inclusive HH:MM clock limits use Beijing time. `overnight` requires arrival on the next calendar day. A leg's seats must also satisfy the overall seat constraints. The generic seat 卧铺 includes conventional and EMU berths. An explicit seat class stays exact.
- `stats.seat_filtered` and `stats.time_filtered` describe rejected rows. `stats.wait_filtered` counts connection candidates outside the wait interval, independent of row counts. The connection carries `extended_stay` when applicable.
- `available_seats.rail` and `available_seats.flight` list in-stock seat names observed in the queried source rows before seat filtering. A listed name can still be excluded by other itinerary constraints.
- `rail_notices` reports the estimated sale date for rail travel beyond the regular 15-day window. Reference rows describe recent observed schedules without prices, seats or bookable plan IDs and do not enter the offer snapshots. When an available dated timetable confirms the sampled time, `target_listed` marks the row.

Example request for a half-day in Beijing, with departure from Beijing after 16:00 and two morning arrivals:

```json
{
  "origin": "dalian", "destination": "wuhan", "dates": ["2026-12-26"],
  "mode": "transfer", "transport": "rail", "via": "beijing",
  "extended_stay": true, "min_wait": 240, "max_wait": 720, "max_transfers": 1,
  "seats": ["卧铺"],
  "leg_windows": [
    {"depart_from":"18:00","depart_to":"23:59","arrive_from":"06:00","arrive_to":"09:59","overnight":true},
    {"depart_from":"16:00","depart_to":"23:59","arrive_from":"06:00","arrive_to":"09:59","overnight":true}
  ]
}
```

For ticket queries, `budget_fen` is in fen, `seats` lists allowed seat classes, `max_transfers` is one or two when connections are enabled, and `min_wait` and `max_wait` are minutes. `luggage`, `prefer_direct` and `avoid_early` affect generalized cost. The independent pricing rule and bounds are described in [ticket planning](agent-ticket-planning.md).

A review lives on the serving process for up to one hour. Changing a proposal invalidates its earlier token. A stale saved revision returns HTTP 409. Confirming a sixth change in a rolling 120-second window returns HTTP 429 and `Retry-After`. PostgreSQL enforces the quota across all the user's itineraries. Manual saves and no-op confirmations do not consume it.

An itinerary stores ordered city visits, minute-precision Beijing-time constraints, per-city budget, lodging and daily plans, per-segment search preferences, and selected ticket quotes. The `return_by` values `depart` and `arrive` represent earliest return departure and latest arrival home. Multi-city and return segments can be saved independently. Each segment can save two boundary city IDs that form a quadrilateral with its endpoints. Connection cities must have their centers inside or on the polygon. Terminal coordinates are used for ground-transfer estimates. Older coordinate-only areas are still accepted.

`POST /agent/journeys/search` returns up to ten ranked options plus individual source warnings. 12306 supplies rail quotes and VariFlight supplies air quotes. The retired RollingGo Flight configuration is inert. Time-value ranking uses the quoted ticket total and the user's CNY value of an hour. Ground transfer times are estimates between verified terminals and local transfer fares are excluded.

### Ticket result pages

Flight legs from VariFlight expose `base_fare_fen`, `tax_fen` and `fuel_fee_fen` in CNY fen. Their sum is already included in `fare_fen`. Preserve all three fields when saving an offer. A zero is a quoted amount. Rail legs and older saved flights may omit the breakdown. Show only the total when details are missing.

Search, route assistance (search) and each all-mode segment (result) expose the same fields. The options array contains up to ten recommendations. The direct and transfers arrays are short compatibility previews. When a transfer city or area is required, direct results remain separate alternatives.

- counts contains retained totals by category. Keys are rail, flight, rail_transfer, flight_transfer and air_rail. Absent keys mean zero. All legs determine the category, including three-leg trips.
- snapshot identifies one immutable search for the authenticated user. expires_at is five minutes after queried_at. A process holds up to 96 snapshots, 16 per user. Oldest entries may expire earlier under pressure. In a replicated deployment, route page requests to the instance that served the search.
- stats.rail_rows and stats.flight_rows count source rows across pairs and dates. unavailable counts rows without a usable quote, filtered counts rejected individual legs and duplicates counts repeated matching quotes. unique counts the remaining distinct legs before sampling. These are separate from validated combination totals. calls counts ticket MCP calls including station lookups. failures counts failed sources across queries. limited means the search returned a partial range.
- POST /agent/journeys/search/page uses the same authentication and response envelope. Send e.g. {"snapshot":"<returned UUID>","category":"rail","page":2}. The data object contains category, page, total and options. Page numbers start at one. Pages contain up to ten offers in the original sort order. Invalid pages, inaccessible snapshots and expired quotes return HTTP 400. No provider or model is called.
- Discard the displayed snapshot when inputs change. Rerun search after expiry. Save a chosen option with queried_at through the existing revision-checked workspace update. Saved tickets remain itinerary references and do not guarantee inventory.

## System APIs

```text
GET /health
GET /errcode
GET /swagger/index.html
```

`/swagger/*any` is available when Swagger is enabled or Gin is not in release mode.
