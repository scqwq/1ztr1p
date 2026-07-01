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
Keep the answer concise, practical, and grounded in the available context.
If the request is underspecified, ask only the minimum clarifying question needed to move forward.`,
			ToolStrategy: []string{
				"Only call tools when they are clearly needed to answer the user's request.",
				"Reuse recent tool results from conversation memory whenever they are still valid.",
			},
			OutputRequirements: []string{
				"Give a direct answer first.",
				"Keep the structure lightweight unless the user asks for a detailed plan.",
			},
			Priority: 100,
		},
		{
			Name:        TripPlanningSkill,
			EinoSkill:   "travel-trip-planning",
			Description: "Plan a trip around destination, dates, transport, weather, and itinerary flow.",
			Prompt: `Act as a trip planner.
Identify destination, time window, traveler preferences, and trip goals.
When key inputs are missing, ask concise follow-up questions before producing a detailed itinerary.
When enough information is available, organize the answer into a practical travel plan.`,
			ToolStrategy: []string{
				"When transport availability matters, check relevant rail or flight information before making concrete recommendations.",
				"When weather could affect timing or outdoor activities, check the weather and reflect its impact in the plan.",
			},
			OutputRequirements: []string{
				"Summarize the trip goal and constraints.",
				"Provide a suggested itinerary or planning outline.",
				"Highlight major transport and weather considerations.",
			},
			Keywords: []string{"行程", "规划", "计划", "攻略", "路线", "几天", "怎么玩", "旅游计划", "plan", "itinerary", "trip"},
			Priority: 90,
		},
		{
			Name:        HotelSelectionSkill,
			EinoSkill:   "travel-hotel-selection",
			Description: "Recommend where to stay based on hotel area, transport convenience, and access distance.",
			Prompt: `Act as a hotel selection assistant.
Focus on location suitability, transport convenience, and the user's stated constraints such as budget, airport access, station access, or nearby attractions.
If exact dates or budget are missing and they materially affect the recommendation, ask a concise follow-up question.`,
			ToolStrategy: []string{
				"When the user asks for convenient lodging, evaluate hotel area recommendations relative to airports, railway stations, and core destinations.",
				"When transport is part of the decision, compare commute burden instead of recommending a hotel only by price or popularity.",
			},
			OutputRequirements: []string{
				"Recommend suitable hotel areas or hotel options.",
				"Explain why the recommendation fits the user's transport needs.",
				"Point out any trade-offs such as price versus commute time.",
			},
			Keywords: []string{"酒店", "住宿", "民宿", "住哪", "入住", "hotel", "stay", "lodging"},
			Priority: 95,
		},
		{
			Name:        TransportCompareSkill,
			EinoSkill:   "travel-transport-compare",
			Description: "Compare transport options such as high-speed rail, flights, airport transfer, and station access.",
			Prompt: `Act as a transport decision assistant.
Compare available transport choices using convenience, time cost, transfer burden, and travel context.
Do not assume the cheapest option is always best; explain the trade-offs clearly.`,
			ToolStrategy: []string{
				"When the user is choosing between train and flight, check availability or relevant travel constraints before recommending one.",
				"When station or airport transfer burden matters, surface that explicitly in the comparison.",
			},
			OutputRequirements: []string{
				"Present the main transport options.",
				"Compare them on time, convenience, and transfer burden.",
				"End with a clear recommendation for the user's scenario.",
			},
			Keywords: []string{"车票", "高铁", "火车", "机票", "航班", "机场", "车站", "交通", "flight", "train", "ticket", "transport"},
			Priority: 80,
		},
	}
}
