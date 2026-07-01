class TicketPlanRequest {
  final String origin;
  final String destination;
  final String travelDate;
  final String displayDate;
  final String objective;
  final String preference;
  final bool acceptTransfer;
  final String budget;
  final String seat;
  final String latestArrival;
  final String notes;

  const TicketPlanRequest({
    required this.origin,
    required this.destination,
    required this.travelDate,
    required this.displayDate,
    required this.objective,
    required this.preference,
    required this.acceptTransfer,
    this.budget = '',
    this.seat = '',
    this.latestArrival = '',
    this.notes = '',
  });

  String get transferPolicy => acceptTransfer
      ? '可以接受合理中转或拆票，主动搜索直达、单次中转、多段候选路线。'
      : '优先直达；只有直达不可用或明显劣于中转方案时才给出中转备选。';

  Map<String, Object?> toJson() => {
    'origin': origin,
    'destination': destination,
    'travel_date': travelDate,
    'display_date': displayDate,
    'objective': objective,
    'preference': preference,
    'accept_transfer': acceptTransfer,
    'transfer_policy': transferPolicy,
    if (budget.isNotEmpty) 'max_budget_cny': budget,
    if (seat.isNotEmpty) 'seat_types': seat,
    if (latestArrival.isNotEmpty) 'latest_arrival': latestArrival,
    if (notes.isNotEmpty) 'notes': notes,
  };

  Map<String, Object?> toPromptFields() => {
    ...toJson(),
    'budget_line': budget.isEmpty ? '' : 'max_budget_cny: $budget',
    'seat_line': seat.isEmpty ? '' : 'seat_types: $seat',
    'latest_arrival_line': latestArrival.isEmpty
        ? ''
        : 'latest_arrival: $latestArrival',
    'notes_line': notes.isEmpty ? '' : 'notes: $notes',
    'request_json': _prettyJson(toJson()),
    'presentation_contract': ticketPlanPresentationContract,
  };
}

class PromptTemplate {
  final String template;

  const PromptTemplate(this.template);

  String format(Map<String, Object?> values) {
    return template
        .replaceAllMapped(RegExp(r'\{([a-zA-Z0-9_]+)\}'), (match) {
          final key = match.group(1)!;
          final value = values[key];
          return value == null ? '' : value.toString();
        })
        .replaceAll(RegExp(r'\n{3,}'), '\n\n')
        .trim();
  }
}

const ticketPlanPresentationContract = '''
必须输出一个合法 fenced JSON 块：
```json plan_presentation
{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "中文短标题",
  "summary": "中文短摘要",
  "notices": [{"title": "重要提示", "body": "数据来源或风险说明", "tone": "warning"}],
  "ticket_options": [],
  "timeline_sections": [],
  "source_status": {"live_data_available": false, "description": "数据来源状态"}
}
```
ticket_options 只能放真实候选方案，禁止放 MCP 工具调用、工具状态、数据不可用声明或校验说明。实时票源不可用或未校验时，ticket_options 必须为空，并把原因放入 notices/source_status。
''';

const ticketPlanPromptTemplate = PromptTemplate('''
智能查询车票路线。

用户输入结构：
{request_json}

origin: {origin}
destination: {destination}
travel_date: {travel_date} ({display_date})
objective: {objective}
preference: {preference}
transfer_policy: {transfer_policy}
{budget_line}
{seat_line}
{latest_arrival_line}
{notes_line}

tool_flow: 先调用 write_plan 抽取约束；再调用可用 12306 MCP 车票工具查询直达、不同中转站、不同分段路线候选；然后把归一化候选传给 search_direct_tickets 和 find_split_ticket_plans。
solver: 将每个车票 leg 视为二元决策变量，使用符号约束检查路线连续性、时间递增、安全换乘、座席可用、预算和到达时间；用 MILP-style 路径选择生成候选，并返回 Pareto frontier。
answer_policy: 推荐前必须调用 validate_ticket_plan；输出最佳方案集合，说明价格/耗时/换乘次数/风险取舍。实时票源不可用、过期或不一致时必须说明不确定性，不要编造车次、价格、余票。
presentation_policy:
{presentation_contract}
''');

String buildTicketPlanPrompt(TicketPlanRequest request) {
  return ticketPlanPromptTemplate.format(request.toPromptFields());
}

String _prettyJson(Map<String, Object?> value) {
  final entries = value.entries
      .map((entry) {
        final encodedValue = entry.value is String
            ? '"${entry.value.toString().replaceAll('"', '\\"')}"'
            : entry.value.toString();
        return '  "${entry.key}": $encodedValue';
      })
      .join(',\n');
  return '{\n$entries\n}';
}
