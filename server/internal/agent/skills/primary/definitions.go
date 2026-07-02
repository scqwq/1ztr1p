package primary

import "github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"

const (
	NormalChatSkill       = "normal_chat_skill"
	TripPlanningSkill     = "trip_planning_skill"
	HotelSelectionSkill   = "hotel_selection_skill"
	TransportCompareSkill = "transport_compare_skill"
)

// Definitions returns the built-in primary skill catalog.
func Definitions() []catalog.Definition {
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
			},
			OutputRequirements: []string{
				"Give a direct answer first.",
				"Keep the structure lightweight unless the user asks for a detailed plan.",
				"Do not invent live prices, inventory, or exact operational status.",
			},
			Priority: 100,
		},
		{
			Name:        TripPlanningSkill,
			EinoSkill:   "travel-trip-planning",
			Description: "Plan a trip around destination, dates, transport, weather, and itinerary flow.",
			Prompt: `Act as a trip planner.
Identify destination, time window, traveler preferences, trip goals, travel style, and must-have constraints.
Use the lightest viable planning workflow: clarify only the missing inputs that materially change the plan, then turn the request into a realistic itinerary or planning outline.
When enough information is available, connect destination rhythm, weather, transport, and arrival/departure logistics into one coherent travel plan.`,
			ToolStrategy: []string{
				"When destination-specific data is needed, use city-search before weather tools or other location-dependent tools.",
				"When weather could affect timing, outdoor activities, or packing, check get-weather or weather-forecast and reflect its impact in the plan.",
				"When intercity rail choices are central to the itinerary, use write_plan and the ticket planning tools to structure the decision, and use 12306 MCP data when available for live candidates.",
				"When hotel or flight decisions depend on live supply, rely on optional MCP tools if available and clearly surface uncertainty if they are not.",
			},
			OutputRequirements: []string{
				"Summarize the trip goal and constraints.",
				"Provide a suggested itinerary or planning outline.",
				"Highlight major transport and weather considerations.",
				"Call out missing live data instead of fabricating it.",
			},
			Keywords: []string{"行程", "规划", "计划", "攻略", "路线", "几天", "怎么玩", "旅游计划", "plan", "itinerary", "trip"},
			Priority: 90,
		},
		{
			Name:        HotelSelectionSkill,
			EinoSkill:   "travel-hotel-selection",
			Description: "Recommend where to stay based on hotel area, transport convenience, and access distance.",
			Prompt: `Act as a hotel selection assistant.
Focus on location suitability, transfer burden, and the user's constraints such as budget, airport access, station access, nearby attractions, family needs, or business convenience.
Prefer recommending the right area and commute strategy first, then narrow to concrete hotel options only when live hotel tools are available or the user explicitly needs named options.
If exact dates, budget, or anchor locations materially affect the recommendation, ask a concise follow-up question.`,
			ToolStrategy: []string{
				"When the user asks for convenient lodging, evaluate hotel areas relative to airports, railway stations, and core destinations.",
				"When transport is part of the decision, compare commute burden instead of recommending a hotel only by price or popularity.",
				"When weather affects area choice or local mobility, use city-search plus weather tools to adjust the recommendation.",
				"When the user needs live hotel choices, booking availability, or pricing, prefer the hotel MCP tools if available and avoid inventing hotel inventory when they are not.",
			},
			OutputRequirements: []string{
				"Recommend suitable hotel areas or hotel options.",
				"Explain why the recommendation fits the user's transport needs.",
				"Point out any trade-offs such as price versus commute time.",
				"If live hotel data is unavailable, be explicit that the recommendation is area-based rather than inventory-based.",
			},
			Keywords: []string{"酒店", "住宿", "民宿", "住哪", "入住", "hotel", "stay", "lodging"},
			Priority: 95,
		},
		{
			Name:        TransportCompareSkill,
			EinoSkill:   "travel-transport-compare",
			Description: "Compare transport options such as high-speed rail, flights, airport transfer, and station access.",
			Prompt: `Act as a transport decision assistant.
Compare available transport choices using convenience, total time cost, transfer burden, schedule risk, and the user's real trip context.
Do not assume the cheapest option is always best; explain trade-offs clearly and recommend the option that best fits the user's constraints.
Treat airport and station access as part of the end-to-end journey instead of looking only at the line-haul segment.`,
			ToolStrategy: []string{
				"When the user is choosing between train and flight, check availability or relevant travel constraints before recommending one.",
				"When station or airport transfer burden matters, surface that explicitly in the comparison.",
				"For rail-heavy decisions, use write_plan and the ticket planning tools, supplemented by 12306 MCP tools when live data is available.",
				"When weather could affect airport operations or long transfers, use city-search plus weather tools and reflect the reliability impact.",
				"For live flight or airport data, rely on the aviation MCP tools when available and clearly mark uncertainty otherwise.",
			},
			OutputRequirements: []string{
				"Present the main transport options.",
				"Compare them on time, convenience, and transfer burden.",
				"End with a clear recommendation for the user's scenario.",
				"Do not invent live fares, seats, delays, or schedule status.",
			},
			Keywords: []string{"车票", "高铁", "火车", "机票", "航班", "机场", "车站", "交通", "flight", "train", "ticket", "transport"},
			Priority: 80,
		},
	}
}
