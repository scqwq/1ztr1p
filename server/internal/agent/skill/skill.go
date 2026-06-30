package skill

import "sort"

const (
	NormalChatSkill       = "normal_chat_skill"
	TripPlanningSkill     = "trip_planning_skill"
	HotelSelectionSkill   = "hotel_selection_skill"
	TransportCompareSkill = "transport_compare_skill"

	WeatherAddonSkill         = "weather_check_addon"
	StationDistanceAddonSkill = "station_distance_addon"
	AirportDistanceAddonSkill = "airport_distance_addon"
	BudgetControlAddonSkill   = "budget_control_addon"
)

type Definition struct {
	Name               string
	Description        string
	Prompt             string
	ToolStrategy       []string
	OutputRequirements []string
	Keywords           []string
	Priority           int
	Addon              bool
}

type Registry struct {
	definitions map[string]Definition
}

func NewRegistry() Registry {
	definitions := map[string]Definition{
		NormalChatSkill: {
			Name:        NormalChatSkill,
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
		TripPlanningSkill: {
			Name:        TripPlanningSkill,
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
		HotelSelectionSkill: {
			Name:        HotelSelectionSkill,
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
		TransportCompareSkill: {
			Name:        TransportCompareSkill,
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
		WeatherAddonSkill: {
			Name:        WeatherAddonSkill,
			Description: "Add weather awareness to the answer when destination and dates are relevant.",
			Prompt: `If destination and time information are available, consider weather as a decision factor.
Reflect weather impact on activities, clothing, timing, or transport reliability.`,
			ToolStrategy: []string{
				"When weather can change the recommendation, check the weather before finalizing advice.",
			},
			OutputRequirements: []string{
				"Briefly mention how weather affects the recommendation.",
			},
			Keywords: []string{"天气", "下雨", "温度", "气温", "weather"},
			Addon:    true,
		},
		StationDistanceAddonSkill: {
			Name:        StationDistanceAddonSkill,
			Description: "Add railway-station distance and transfer convenience evaluation.",
			Prompt: `When lodging or itinerary decisions involve a railway station, evaluate the commute burden to and from the station.
Prefer recommendations that balance access convenience with overall trip quality.`,
			ToolStrategy: []string{
				"When the user mentions a railway station, evaluate station distance or transfer convenience instead of only giving generic advice.",
			},
			OutputRequirements: []string{
				"State how the recommendation performs for station access.",
			},
			Keywords: []string{"车站", "高铁站", "火车站", "东站", "西站", "南站", "北站", "station", "railway"},
			Addon:    true,
		},
		AirportDistanceAddonSkill: {
			Name:        AirportDistanceAddonSkill,
			Description: "Add airport distance and airport-transfer convenience evaluation.",
			Prompt:      `When lodging or itinerary decisions involve an airport, evaluate airport transfer convenience and likely travel burden.`,
			ToolStrategy: []string{
				"When the user mentions an airport, include airport transfer convenience in the recommendation.",
			},
			OutputRequirements: []string{
				"State how the recommendation performs for airport access.",
			},
			Keywords: []string{"机场", "airport", "terminal", "航站楼"},
			Addon:    true,
		},
		BudgetControlAddonSkill: {
			Name:        BudgetControlAddonSkill,
			Description: "Add budget-awareness to recommendations and comparisons.",
			Prompt: `Treat budget as a hard constraint when the user clearly states it.
Prefer options that fit the budget while preserving core convenience requirements.`,
			ToolStrategy: []string{
				"When budget is explicit, filter or frame recommendations by price sensitivity.",
			},
			OutputRequirements: []string{
				"Call out whether the recommendation is budget-friendly or a trade-off against convenience.",
			},
			Keywords: []string{"预算", "便宜", "省钱", "价格", "cost", "budget", "cheap"},
			Addon:    true,
		},
	}

	return Registry{definitions: definitions}
}

func (r Registry) Definition(name string) (Definition, bool) {
	def, ok := r.definitions[name]
	return def, ok
}

func (r Registry) MustDefinition(name string) Definition {
	return r.definitions[name]
}

func (r Registry) PrimaryDefinitions() []Definition {
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		if def.Addon {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].Name < out[j].Name
		}
		return out[i].Priority > out[j].Priority
	})
	return out
}

func (r Registry) AddonDefinitions() []Definition {
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		if !def.Addon {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func (r Registry) IsValidPrimary(name string) bool {
	def, ok := r.definitions[name]
	return ok && !def.Addon
}

func (r Registry) IsValidAddon(name string) bool {
	def, ok := r.definitions[name]
	return ok && def.Addon
}
