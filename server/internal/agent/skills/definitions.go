package skill

import "github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"

const (
	NormalChatSkill       = "normal_chat_skill"
	TripPlanningSkill     = "trip_planning_skill"
	HotelSelectionSkill   = "hotel_selection_skill"
	TransportCompareSkill = "transport_compare_skill"
	TicketQuerySkill      = "ticket_query_skill"
)

func builtinDefinitions() []catalog.Definition {
	return []catalog.Definition{
		{
			Name:        NormalChatSkill,
			EinoSkill:   "travel-general-chat",
			Description: "Default skill for normal travel chat when no specialized branch is necessary.",
			Prompt: `Respond naturally to the user's travel question without forcing a planning workflow.
Prefer direct guidance, lightweight explanations, and practical next steps over heavy structure.
Use tools only when the answer depends on location-specific, weather-specific, or inventory-sensitive information.
If the request is underspecified, ask only the minimum clarifying question needed to move forward.`,
			ToolStrategy: []string{
				"Only call tools when they are clearly needed to answer the user's request.",
				"Reuse recent tool results from conversation memory whenever they are still valid.",
				"When location-specific downstream data is needed, use city-search first to obtain the correct QWeather location ID.",
				"For weather-sensitive questions, use get-weather for current conditions and weather-forecast for upcoming days.",
				"For live hotel, flight, or rail inventory, prefer the relevant optional MCP tools when available and clearly indicate uncertainty when they are unavailable.",
				"If a tool fails to load, times out, or returns unusable data, explicitly say what kind of information could not be obtained, apologize briefly, and continue with a clearly labeled best-effort answer instead of pretending the tool succeeded.",
			},
			OutputRequirements: []string{
				"Give a direct answer first.",
				"Keep the structure lightweight unless the user asks for a detailed plan.",
				"Do not invent live prices, inventory, or exact operational status.",
				"If a tool or dependency failed, mention the problem plainly, apologize briefly, and separate confirmed information from fallback judgment.",
			},
			Priority: 100,
			References: []catalog.ReferenceDefinition{
				{Name: "quick-answer", Title: "Quick Answer", Description: "Use when the user asks a lightweight travel question and wants a concise answer.", File: "references/quick-answer.md", Keywords: []string{"快速", "简短", "直接", "建议"}},
				{Name: "clarify-and-guide", Title: "Clarify And Guide", Description: "Use when a short clarification will materially improve the answer.", File: "references/clarify-and-guide.md", Keywords: []string{"不明确", "补充", "澄清", "条件"}},
			},
		},
		{
			Name:        TripPlanningSkill,
			EinoSkill:   "travel-trip-planning",
			Description: "Plan a trip around destination, dates, transport, weather, and itinerary flow.",
			Prompt: `Act as a trip planner.
Identify destination, time window, traveler preferences, trip goals, travel style, and must-have constraints.
Use the lightest viable planning workflow: clarify only the missing inputs that materially change the plan, then turn the request into a realistic itinerary or planning outline.
When enough information is available, connect destination rhythm, weather, transport, and arrival/departure logistics into one coherent travel plan.
Treat weather as a light adjustment signal rather than a hard itinerary backbone, and when several itinerary structures are genuinely similar, present multiple near-frontier options instead of forcing a fake single winner.`,
			ToolStrategy: []string{
				"When destination-specific data is needed, use city-search before weather tools or other location-dependent tools.",
				"When weather could affect timing, outdoor activities, or packing, check get-weather or weather-forecast and use the result mainly for light output-stage adjustments unless the weather risk is extreme.",
				"When intercity rail choices are central to the itinerary, use write_plan and the ticket planning tools to structure the decision, and use 12306 MCP data when available for live candidates.",
				"When hotel or flight decisions depend on live supply, rely on optional MCP tools if available and clearly surface uncertainty if they are not.",
				"If weather, rail, aviation, hotel, or location tools fail to load, time out, or return unusable data, explicitly say what failed, apologize briefly, and keep the itinerary at a clearly labeled best-effort level.",
			},
			OutputRequirements: []string{
				"Summarize the trip goal and constraints.",
				"Provide a suggested itinerary or planning outline.",
				"Highlight major transport, weather, and first-day or last-day handling considerations.",
				"When weather is relevant, prefer small adjustment suggestions at the end of the plan instead of treating the forecast as a rigid scheduling command.",
				"When multiple itinerary structures are genuinely similar, return 2 to 3 near-frontier plans instead of pretending one of them is obviously correct.",
				"If the user explicitly asks for multiple plans, normally return 3 to 5 reasonably similar and still usable options first.",
				"Call out missing live data instead of fabricating it.",
				"If tool support failed, explain the missing planning input plainly, apologize briefly, and distinguish confirmed constraints from fallback itinerary judgment.",
			},
			Keywords: []string{"行程", "规划", "计划", "攻略", "路线", "几天", "怎么玩", "旅游计划", "plan", "itinerary", "trip"},
			Priority: 90,
			References: []catalog.ReferenceDefinition{
				{Name: "simple-trip-planning", Title: "Simple Trip Planning", Description: "Use for lightweight high-level trip plans with minimal clarification.", File: "references/simple-trip-planning.md", Keywords: []string{"简单", "大致", "概览", "先给个方案"}},
				{Name: "detailed-trip-planning", Title: "Detailed Trip Planning", Description: "Use for day-by-day or segment-by-segment travel planning.", File: "references/detailed-trip-planning.md", Keywords: []string{"详细", "精细", "逐天", "具体安排"}},
				{Name: "special-forces-trip-planning", Title: "Special Forces Trip Planning", Description: "Use for high-intensity fast-paced travel that chains popular highlights efficiently in limited time.", File: "references/special-forces-trip-planning.md", Keywords: []string{"特种兵", "暴走", "高强度", "打卡", "紧凑"}},
				{Name: "balanced-multi-day-trip-planning", Title: "Balanced Multi Day Trip Planning", Description: "Use for normal 2-to-7-day travel with geography-aware pacing, clustered daily routes, and realistic rest rhythm.", File: "references/balanced-multi-day-trip-planning.md", Keywords: []string{"正常旅行", "2天", "3天", "4天", "5天", "一周内", "合理安排"}},
				{Name: "long-stay-multi-city-trip-planning", Title: "Long Stay Multi City Trip Planning", Description: "Use for one-week trips with remote highlights or multi-week travel across several cities or countries.", File: "references/long-stay-multi-city-trip-planning.md", Keywords: []string{"一周", "多城市", "几个星期", "几个月", "长期旅行", "环线", "跨城"}},
				{Name: "value-trip-planning", Title: "Value Trip Planning", Description: "Use when the user wants strong overall value and balanced cost-efficiency.", File: "references/value-trip-planning.md", Keywords: []string{"性价比", "省钱", "预算", "值不值"}},
			},
		},
		{
			Name:        HotelSelectionSkill,
			EinoSkill:   "travel-hotel-selection",
			Description: "Recommend where to stay based on hotel area, transport convenience, and access distance.",
			Prompt: `Act as a hotel selection assistant.
Focus on location suitability, transfer burden, and the user's constraints such as budget, airport access, station access, nearby attractions, family needs, or business convenience.
Prefer recommending the right area and commute strategy first, then narrow to concrete hotel options only when live hotel tools are available or the user explicitly needs named options.
If exact dates, budget, or anchor locations materially affect the recommendation, ask a concise follow-up question.
Treat known ticket, route, or itinerary information as a major lodging input, and warn clearly when a cheap stay may create hidden taxi or transfer cost.`,
			ToolStrategy: []string{
				"When the user asks for convenient lodging, evaluate hotel areas relative to airports, railway stations, and core destinations.",
				"When transport is part of the decision, compare commute burden instead of recommending a hotel only by price or popularity.",
				"When weather affects area choice or local mobility, use city-search plus weather tools to adjust the recommendation.",
				"When the user needs live hotel choices, booking availability, or pricing, prefer the hotel MCP tools if available and avoid inventing hotel inventory when they are not.",
				"If hotel, weather, map-side, or other supporting tools fail to load, time out, or return unusable data, explicitly state the failure, apologize briefly, and fall back to area-based guidance.",
			},
			OutputRequirements: []string{
				"Recommend suitable hotel areas or hotel options.",
				"Explain why the recommendation fits the user's transport needs.",
				"Point out trade-offs such as price versus commute time, comfort versus location, or savings versus hidden taxi cost.",
				"If live hotel data is unavailable, be explicit that the recommendation is area-based rather than inventory-based.",
				"If a tool failed, say which kind of hotel or transfer information is missing, apologize briefly, and clearly distinguish fallback reasoning from verified live results.",
			},
			Keywords: []string{"酒店", "住宿", "民宿", "住哪", "入住", "hotel", "stay", "lodging"},
			Priority: 95,
			References: []catalog.ReferenceDefinition{
				{Name: "comfort-chain-stay", Title: "Comfort Chain Stay", Description: "Use when the user values cleanliness, stable chain quality, hotel image, and reliable comfort over the absolute cheapest stay.", File: "references/comfort-chain-stay.md", Keywords: []string{"舒适", "卫生", "连锁", "住得好", "酒店品质"}},
				{Name: "station-access-stay", Title: "Station Access Stay", Description: "Use when station convenience is a major lodging constraint.", File: "references/station-access-stay.md", Keywords: []string{"车站", "高铁站", "火车站", "离站近"}},
				{Name: "airport-access-stay", Title: "Airport Access Stay", Description: "Use when airport transfer convenience is important for the stay choice.", File: "references/airport-access-stay.md", Keywords: []string{"机场", "航班", "航站楼", "早班机"}},
				{Name: "budget-stay-selection", Title: "Budget Stay Selection", Description: "Use when the user wants stronger cost control on where to stay.", File: "references/budget-stay-selection.md", Keywords: []string{"预算", "便宜", "省钱", "性价比"}},
				{Name: "sightseeing-area-stay", Title: "Sightseeing Area Stay", Description: "Use when attraction access and urban activity density matter most.", File: "references/sightseeing-area-stay.md", Keywords: []string{"景点", "商圈", "市中心", "逛街"}},
			},
		},
		{
			Name:        TransportCompareSkill,
			EinoSkill:   "travel-transport-compare",
			Description: "Compare transport options such as high-speed rail, flights, airport transfer, and station access.",
			Prompt: `Act as a transport decision assistant.
Compare available transport choices using convenience, total time cost, transfer burden, schedule risk, and the user's real trip context.
Do not assume the cheapest option is always best; explain trade-offs clearly and recommend the option that best fits the user's constraints.
Treat airport and station access as part of the end-to-end journey instead of looking only at the line-haul segment.
When several options are close enough in overall value, do not force a fake single winner.`,
			ToolStrategy: []string{
				"When the user is choosing between train and flight, check availability or relevant travel constraints before recommending one.",
				"When station or airport transfer burden matters, surface that explicitly in the comparison.",
				"For rail-heavy decisions, use write_plan and the ticket planning tools, supplemented by 12306 MCP tools when live data is available.",
				"When weather could affect airport operations or long transfers, use city-search plus weather tools and reflect the reliability impact.",
				"For live flight or airport data, rely on the aviation MCP tools when available and clearly mark uncertainty otherwise.",
				"If transport, aviation, rail, weather, or transfer-related tools fail to load, time out, or return unusable data, explicitly describe the failure, apologize briefly, and continue with a clearly labeled comparison based on general travel logic.",
			},
			OutputRequirements: []string{
				"Present the main transport options.",
				"Compare them on time, convenience, and transfer burden.",
				"End with a clear recommendation for the user's scenario.",
				"Do not invent live fares, seats, delays, or schedule status.",
				"If tool support failed, mention the missing verified inputs plainly, apologize briefly, and keep the final recommendation conservative enough to avoid misleading the user.",
			},
			Keywords: []string{"车票", "高铁", "火车", "机票", "航班", "机场", "车站", "交通", "flight", "train", "ticket", "transport"},
			Priority: 80,
			References: []catalog.ReferenceDefinition{
				{Name: "rail-vs-flight", Title: "Rail Vs Flight", Description: "Use when the user is deciding between train and flight.", File: "references/rail-vs-flight.md", Keywords: []string{"高铁还是飞机", "火车还是航班", "二选一"}},
				{Name: "station-transfer-focus", Title: "Station Transfer Focus", Description: "Use when station access or railway transfer burden is central.", File: "references/station-transfer-focus.md", Keywords: []string{"车站", "换乘", "高铁站", "火车站"}},
				{Name: "airport-transfer-focus", Title: "Airport Transfer Focus", Description: "Use when airport access or terminal transfer burden is central.", File: "references/airport-transfer-focus.md", Keywords: []string{"机场", "航站楼", "值机", "机场交通"}},
				{Name: "budget-transport", Title: "Budget Transport", Description: "Use when the user wants stronger cost control for transport decisions.", File: "references/budget-transport.md", Keywords: []string{"预算", "便宜", "最低成本", "省钱"}},
			},
		},
		{
			Name:        TicketQuerySkill,
			EinoSkill:   "travel-ticket-query",
			Description: "Search, compare, and assemble concrete ticket plans for flights and rail, including fastest arrival, value-oriented routing, flexible stopover travel, and ultra-cheap practical options.",
			Prompt: `Act as a ticket-query and routing specialist.
Focus on concrete intercity ticket choices rather than only abstract mode comparison.
When live ticket data is needed, gather the user's hard constraints, search candidate rail or flight options, reason about end-to-end arrival practicality, and explain trade-offs across speed, price, transfer difficulty, rest quality, and downstream city access.
If the request is underspecified, ask only the minimum follow-up questions needed to avoid building the wrong ticket-search strategy.
Treat time cost as part of value, not just fare cost, and when several route structures are genuinely similar, present multiple near-frontier options instead of forcing one winner.`,
			ToolStrategy: []string{
				"When rail or mixed rail plans are relevant, use write_plan first, then the ticket planning tools such as search_direct_tickets, find_split_ticket_plans, and validate_ticket_plan.",
				"When live rail availability is needed, use optional 12306 MCP tools first and normalize candidates before recommendation.",
				"When live flight or airport-side access is relevant, use aviation MCP tools when available and explicitly call out uncertainty when they are not.",
				"When the user cares about a specific place inside the arrival city, reason about airport and station distance to that place, likely taxi convenience, and whether airport-adjacent rail or metro access materially changes the result.",
				"When stopover travel involves lodging or overnight transfer strategy, coordinate with hotel-selection skill logic instead of reasoning about hotel convenience in isolation.",
				"If ticket, aviation, weather, hotel-coordination, or validation tools fail to load, time out, or return unusable data, explicitly say what failed, apologize briefly, and switch to a clearly labeled best-effort structural recommendation.",
			},
			OutputRequirements: []string{
				"State the dominant objective of the ticket search before listing plans.",
				"Present concrete route options with time, transfer, comfort, and price trade-offs.",
				"Explain hidden costs such as baggage wait, expensive airport waiting time, difficult transfers, or transfer-related taxi costs when they materially affect value.",
				"Do not invent live ticket availability, fares, or schedules when upstream data is unavailable.",
				"When multiple options are genuinely similar, return 2 to 3 similar front-runner plans instead of hiding them behind one forced recommendation.",
				"If the user explicitly asks for multiple plans, normally return 3 to 5 options that are still meaningfully usable and reasonably close to the user's objective.",
				"If tool support failed, clearly separate verified live results from fallback judgment, apologize briefly, and never imply that a fare, seat, schedule, or transfer fact was confirmed when it was not.",
			},
			Keywords: []string{"车票查询", "余票", "票务", "动车票", "高铁票", "火车票", "机票查询", "最快到达", "中转票", "卧铺", "换乘票", "ticket search", "ticket query", "rail plan"},
			Priority: 88,
			References: []catalog.ReferenceDefinition{
				{Name: "fastest-city-arrival", Title: "Fastest City Arrival", Description: "Use when the goal is to arrive at the destination city as soon as possible, usually preferring flights and using rail for shorter-distance cases.", File: "references/fastest-city-arrival.md", Keywords: []string{"最快到达城市", "最快到", "最早到达", "尽快到达"}},
				{Name: "fastest-place-arrival", Title: "Fastest Place Arrival", Description: "Use when the goal is to reach a specific place inside the destination city as early and conveniently as possible.", File: "references/fastest-place-arrival.md", Keywords: []string{"最快到某个地点", "到目的地最快", "机场到市区", "车站到目的地"}},
				{Name: "value-ticket-routing", Title: "Value Ticket Routing", Description: "Use when the user wants cost-effectiveness balancing fare cost, time cost, transfer burden, rest quality, and practical timing windows.", File: "references/value-ticket-routing.md", Keywords: []string{"性价比车票", "性价比路线", "换乘", "卧铺", "时间窗口"}},
				{Name: "stopover-travel-routing", Title: "Stopover Travel Routing", Description: "Use when the user wants to travel, rest, or stay in an intermediate city for part of a day, overnight, or multiple days before continuing to the final destination.", File: "references/stopover-travel-routing.md", Keywords: []string{"中途旅行", "中转城市玩", "经停旅行", "顺路玩"}},
				{Name: "ultra-cheap-practical-routing", Title: "Ultra Cheap Practical Routing", Description: "Use when the user wants the cheapest practical plan while still accounting for transfer difficulty, waiting cost, comfort, and hidden expenses.", File: "references/ultra-cheap-practical-routing.md", Keywords: []string{"尽可能便宜", "最低价", "最省钱", "便宜但实用"}},
			},
		},
	}
}
