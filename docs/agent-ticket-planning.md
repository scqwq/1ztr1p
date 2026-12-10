# 简旅 Agent 便宜车票路径规划设计

## Web 地图规划

地图规划保存在独立的行程草稿中。票源查询和草稿保存由各自接口处理，草稿允许留空日期，提交查票前需填写每段出发日。

- 单程查询按城市和出发日查询，直达结果独立展示。指定的换乘城市必须经过。两侧边界城市与起终点组成四边形，规划器核验候选换乘的两个交通站点是否都在选区内。
- 自动中转先按绕行距离与枢纽等级筛城市，再查分段方案。初次查最多八个候选城市。如果已找到空铁方案，可以在查完前五个城市后提前结束。候选方案按所选的价格或总耗时排序。
- 空铁联运包含机场和车站之间的接驳时间、费用及必要缓冲。查换乘时限定等待间隔不超过六小时，跨午夜时会查询下一出发日。多城旅行允许主动停留，按指定顺序和每段出发日校验前后能否衔接。
- 城市目录和票源现为联调数据。替换票源时，通过 `journey.Provider` 适配实际可售分段。站点之间的接驳时间和费用由独立的 `journey.Connector` 提供。两个适配器在路由组装处注入，规划器继续复用。对账、出票和实时库存由后续业务接口处理。

查票请求走 `POST /agent/journeys/search`，保存和更新分别走 `POST /agent/journeys` 与 `PUT /agent/journeys/:id`。首页通过 `GET /agent/journeys` 读取本账号的草稿，可把站点与停留日期带入已有的旅游规划和聊天入口。

## 目标

简旅 Agent 的车票规划能力分为两层：

- 实时票源层：优先使用可用的 12306 MCP 或其他第三方 MCP 查询站点、余票、直达、中转、经停等实时信息。
- 规划求解层：简旅后端负责把候选票转换成结构化约束问题，用符号约束、MILP 风格的路径选择和帕累托最优排序产出可解释方案。

这样做可以避免 Agent 直接“口算”路线，也避免 MCP 工具失败时整段对话断开。

## 当前实现状态

当前仓库已经实现以下本地 Agent 工具：

- `write_plan`：提取路线、日期、预算、座席、时间窗、换乘偏好等约束。
- `search_direct_tickets`：标准化、过滤和排序直达候选票；没有候选票时会提示需要实时票源。
- `find_split_ticket_plans`：把候选区间票组合成直达、中转或拆票方案，并按约束过滤。
- `validate_ticket_plan`：在最终推荐前校验路线连续性、时间递增、换乘窗口、预算、座席和可用性。

外部实时数据当前通过可选 MCP 扩展进入工具目录：

- 12306 MCP：`server/mcp/12306` 锁定 `12306-mcp` 版本。在 `server/` 下运行 `npm ci --prefix mcp/12306` 后，Go 用 `node` 启动本地程序，用于真实火车票查询。
- ModelScope RollingGo MCP：用于酒店、住宿和酒店预订类实时数据。
- ModelScope VariFlight MCP：用于航班、票价、航班状态和中转类实时数据。

MCP 初始化失败或 `MODELSCOPE_TOKEN` 缺失时，服务会记录 warning 并跳过对应工具，不阻塞后端启动。本地规划工具仍可工作，但不能把缺失实时数据的结果描述为确定库存。

## Agent 工作流

1. `write_plan`
   提取出发地、目的地、日期、预算、座席、最晚到达、是否接受中转、最小换乘时间等约束，并写成结构化计划。
2. 实时票源工具
   优先调用 12306 MCP 获取真实候选票，包括直达票、可换乘区间、经停站、余票和价格。没有实时结果时必须说明不确定性。
3. `search_direct_tickets`
   对直达候选票做标准化过滤和帕累托排序。如果没有传入候选票，会返回需要票源的 observation，提示 Agent 先调用实时工具。
4. `find_split_ticket_plans`
   把候选区间票建模成路径选择问题，枚举可行路径并按 MILP 风格约束过滤，再输出非支配解。
5. `validate_ticket_plan`
   在最终推荐前检查硬约束。没有通过校验的方案不能作为最终推荐。

## 求解模型

候选票腿记为 `leg_i`，二元变量为：

```text
x_i = 1 表示选择 leg_i
x_i = 0 表示不选择 leg_i
```

硬约束：

- 起点必须等于用户出发地。
- 终点必须等于用户目的地。
- 上一段到达站必须等于下一段出发站。
- 下一段出发时间必须晚于上一段到达时间。
- 换乘等待时间必须在 `[min_transfer_minutes, max_transfer_minutes]` 内。
- 座席、余票、预算、最早出发、最晚到达必须满足用户约束。
- 中转次数不能超过 `max_transfers`。

优化目标采用字典序：

```text
minimize(total_price_cny, total_minutes, transfer_count)
```

当价格、耗时、换乘次数互相冲突时，不压成单一答案，而是输出帕累托前沿。最终回答应先给推荐方案，再给有意义的 1-3 个备选方案。

## 工具缓存和失败重试

工具目录会经过多层包装：

- Redis 工具结果缓存：同一会话内可复用近期工具结果，减少重复实时查询。
- Panic safety：工具 panic 会被转成受控错误。
- Tool error observation：工具返回 error 时，不让 Runner 直接中断，而是把错误转成可读 observation。

工具失败 observation 示例：

```json
{
  "ok": false,
  "error_type": "tool_call_failed",
  "message": "origin, destination, and travel_date are required",
  "tool_name": "search_direct_tickets",
  "retryable": true,
  "hint": "Read this error as an observation, fix invalid arguments or choose an alternate tool, then retry if the user goal still requires the tool."
}
```

`cheap_ticket_planner` prompt 明确要求 Agent 读取这类 observation，修正参数或换工具后重试。

## Prompt Profile

后端 `cheap_ticket_planner` profile 通过模板分区组织：

- `role`：定义车票规划 Agent 身份。
- `tool_policy`：规定工具调用顺序。
- `solver_policy`：说明符号约束、MILP 风格变量和帕累托前沿。
- `retry_policy`：要求工具失败后基于错误 observation 自动重试。
- `final_answer_policy`：要求中文回答、先推荐再备选、不编造车次价格余票。

触发词包括：`车票`、`火车票`、`高铁`、`动车`、`12306`、`中转`、`换乘`、`便宜票`、`抢票`、`train ticket`、`rail`。

## ModelScope/MCP 使用边界

ModelScope MCP 已经不只是“后续扩展方向”，当前服务端会尝试接入：

- RollingGo：酒店、住宿、酒店预订相关实时数据。
- VariFlight：航班、机票、航班状态、延误和航空中转相关实时数据。

这些工具可以帮助跨交通方式或住宿规划，但不能替代最终约束校验。第三方 MCP 只负责取数或执行外部动作；是否可推荐、是否满足用户约束，仍应由本地规划工具和 `validate_ticket_plan` 控制。

后续可以继续评估的 MCP 方向：

- 地图/地理编码 MCP：用于城市、车站、机场、酒店位置归一化。
- 日历/假期 MCP：用于识别节假日、春运、周末客流风险。
- 巴士/城际交通 MCP：用于跨交通方式比价。
- 支付/订单 MCP：仅在有明确安全边界和用户确认后接入。

## 输出约束

- 不编造车次、价格、余票、座席、航班价格、航班状态、酒店价格或库存。
- 实时工具不可用、返回为空或结果冲突时，必须说明不确定性。
- 最终答案默认中文。
- 先给推荐方案，再给有意义的备选方案。
- 对价格、耗时和换乘次数存在取舍时，说明为什么推荐当前方案。
