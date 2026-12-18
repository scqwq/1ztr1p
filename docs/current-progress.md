# 当前进度总览

本文档记录当前仓库实现进度，帮助后续开发、文档和 Agent 协作避免把已完成能力、实验能力和占位能力混在一起。

## Backend

已落地：

- Go Gin HTTP 服务，入口位于 `server/cmd/server` 和兼容根入口 `server/main.go`。
- `.env` 配置加载，必需配置包括 `OPENAI_API_KEY`、`POSTGRES_DSN`、`JWT_SECRET`。
- PostgreSQL + GORM 自动迁移：`User`、`Conversation`、`Message`、`ToolCall`。
- Redis 连接、工具结果缓存、会话缓存辅助和固定窗口限流；Redis 失败时服务降级继续运行。
- JWT auth：注册、登录、刷新、退出。
- OpenAI-compatible chat：JSON、multipart 图片、SSE streaming。
- 会话记忆：新会话创建、继续已有会话、历史消息持久化、工具调用记录。
- 会话 API：列表、历史、删除、重命名。
- 异步 Agent 任务：创建、查询、状态快照、chunks、结果、错误、规划 graph。
- GenUI/A2UI streaming endpoint。
- Swagger 注解与生成产物，默认非 release 模式可访问 Swagger UI。
- 自定义 errcode catalog 和 `/errcode` 接口。

仍需注意：

- 异步任务快照存入 PostgreSQL，重启后正在执行的任务会标记为中断。
- Redis conversation cache 是读取/回放辅助，不是所有会话状态的唯一来源。
- Rate limit 依赖 Redis；Redis 不可用时会降级。
- Swagger 产物是生成文件，应通过注解和脚本更新。

## Web
- 路线支持按程指定出发、抵达时段、次日到达和席别。指定城市的长时间停留可设置为 24 小时以内，普通换乘仍为 6 小时以内。助手条件可回填至手动表单。
- 路线助手默认按文字修改冲突条件，可切换为表单优先。生效条件支持手动回填。推荐摘要和分类复用同一次查票，普通对话、路线和城市助手共用 Markdown 渲染。
- 四个入口共享账号下的行程。旧版路线草稿可接着编辑，用户可以先保存未补齐的城市、日期、住宿和交通。
- 路线页显示继承的到离时间，普通查票与助手使用同样的行程边界。席别和舱位可以分组勾选，查票后补充票源实际返回的在售类型。
- 超出常规铁路预售期时，结果展示预计开售日与近期直达班次参考。参考班次不参与报价、选票或费用合计。
- 行程助手通过工具生成一份累积预览，用户确认后写入。行程版本和预览令牌共同防止覆盖新修改。待确认预览保留在服务进程内一小时，已确认行程和用户写入额度存储在 PostgreSQL。
- 路线规划使用 12306 与飞常准。综合推荐最多 10 条，五类方案独立分页，整趟查询可按段展开并选用。报价快照在服务进程内保留五分钟。城市内规划支持调整每站起止时间、预算、住宿和每日安排。

## Agent and Tools

已落地：

- Eino ReAct 按对话、城市内、路线三种职责装配，专精入口有服务端工具和技能白名单。
- 城市内使用 `propose_visit_changes` 和 `estimate_local_travel`，校验分时活动、住宿接驳、最早出门和已知费用。硬冲突最多局部修正一次，开放时间或费用不全时提示待核实。
- 城市助手接受自由描述，也可以锁定已选的表单偏好。用户可按地址选择住宿门店、仅指定区域，或手填地址与地图选点。住宿位置与报价分别核实。
- 同城支持多段住宿和按天填写行李安排。城市页按抵达、住宿、离站展示接驳，总览编辑可以直接打开住宿、预算或对应日期活动。AI 按住宿 ID 与行李日期提议局部改动。
- 路线入口可在搜索前补充限制，使用同一 Go 规划器与直接查票共享校验，支持两次中转、设置旅行停留、分段汇总。工具和数据权限见 [Agent 配置](../AGENTS.md#web-agent-workflows)。
- Prompt profile 选择：默认旅行助手、轻量回答、便宜车票规划。
- 城市搜索、实时天气、天气预报工具。
- 车票规划本地工具：`write_plan`、`search_direct_tickets`、`find_split_ticket_plans`、`validate_ticket_plan`。
- 12306 MCP 可选工具接入。
- 飞常准和高德直连。RollingGo 航班停用。聊天及城市助手按需调用 RollingGo 酒店和景点门票查询，按日期核实库存和价格，不下单。
- 工具结果缓存、panic safety、工具错误 observation 包装。
- Prompt 明确要求不编造实时库存、价格、票量、航班或酒店可用性。

仍需注意：

- MCP 工具不可用时服务仍会启动；Agent 必须说明实时数据不确定性。
- 车票方案只有通过 `validate_ticket_plan` 后才能作为最终推荐。
- 未来接入支付、下单或外部执行工具前，需要用户确认和安全边界设计。

## Flutter App

已落地：

- Flutter Android 客户端，包名和源码位于 `app/`。
- `go_router` guarded routing：未登录进入登录页，已登录进入 trip shell。
- Token 持久化与 auth provider。
- 登录、行程首页、目的地搜索、普通 chat、异步规划、个人中心、消息中心、通知设置、地图探索等页面。
- 简旅品牌视觉、MiSans 字体、启动图和图标资产。
- Chat SSE 解码、`conversation_id` header/chunk 处理和会话继续。
- Async planning：提交任务、查询任务、轮询、任务 drawer、Agent 节点图、Markdown 结果展示。
- 本地消息中心记录异步任务完成/失败结果。
- 本地通知服务与通知设置页面。
- `flutter_map` 地图、定位按钮、定位失败兜底和更清晰的地图瓦片。
- 统一 toast 错误提示和开发侧详细错误日志。

仍需注意：

- 行程首页部分计划卡片、探索区域和地点内容来自 `app/lib/mock/trip_mock_data.dart`。
- Async planning drawer 的任务列表是客户端会话内状态，不是服务端持久任务列表。
- 个人中心资料目前仍以静态/占位数据为主。
- 地图使用 raster tile provider，并非完整原生矢量地图 SDK。
- 本地通知与消息中心主要服务于客户端体验，还没有完整跨设备同步。

## Documentation

已落地：

- 根目录 `AGENTS.md` 与 `CLAUDE.md` 是当前代理协作规则入口。
- `docs/server-structure.md` 描述真实服务端结构。
- `docs/chat-api.md` 描述当前认证、chat、conversation、async、GenUI 和系统接口。
- `docs/agent-ticket-planning.md` 描述当前便宜车票规划模型、工具链和输出约束。
- `server/docs/swagger/` 存放生成后的 OpenAPI 文档。

仍需注意：

- 根目录 `README.md`、`app/README.md`、`server/README.md` 仍可进一步补充，但本轮未修改。
- 修改接口后应同步更新 Swagger 注解、重新生成 `server/docs/swagger/`，并检查 `docs/chat-api.md` 是否需要更新。
