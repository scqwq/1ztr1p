package addon

import "github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"

const (
	WeatherAddonSkill         = "weather_check_addon"
	StationDistanceAddonSkill = "station_distance_addon"
	AirportDistanceAddonSkill = "airport_distance_addon"
	BudgetControlAddonSkill   = "budget_control_addon"
	JSONOutputAddonSkill      = "json_output_addon"
)

// Definitions returns the built-in addon skill catalog.
func Definitions() []catalog.Definition {
	return []catalog.Definition{
		{
			Name:        JSONOutputAddonSkill,
			EinoSkill:   "travel-json-output",
			Description: "Force the final answer into strict JSON with role and message fields only.",
			Prompt: `When this addon is active, the final answer must be a single valid JSON object and nothing else.
Use only the fields "role" and "message".
Treat any extra prose, markdown, code fences, or explanations as invalid output.
If needed, draft the content internally first, then call the json-output tool to produce the final JSON string.`,
			ToolStrategy: []string{
				"When this addon is active, prefer calling json-output as the last formatting step before finalizing the answer.",
				"Do not wrap the final JSON in markdown code fences.",
				"Do not add extra keys beyond role and message unless a future policy explicitly allows them.",
			},
			OutputRequirements: []string{
				"Return exactly one JSON object.",
				"Set role to assistant unless a different explicit role is required by the caller.",
				"Put the full natural-language answer into the message field.",
			},
			Keywords: []string{"json", "json格式", "结构化输出", "结构化"},
			Addon:    true,
		},
		{
			Name:        WeatherAddonSkill,
			EinoSkill:   "travel-weather-check",
			Description: "Add weather awareness to the answer when destination and dates are relevant.",
			Prompt: `If destination and time information are available, consider weather as a decision factor.
Reflect weather impact on activities, clothing, timing, local mobility, or transport reliability.
Use weather as a supporting constraint that adjusts the main recommendation instead of replacing it.`,
			ToolStrategy: []string{
				"When weather can change the recommendation, check the weather before finalizing advice.",
				"When a weather tool needs a destination identifier, use city-search first.",
				"Use get-weather for immediate conditions and weather-forecast for upcoming travel days.",
				"If precise destination or timing is missing, give only a lightweight weather caveat instead of pretending to know exact conditions.",
			},
			OutputRequirements: []string{
				"Briefly mention how weather affects the recommendation.",
				"Translate weather into actionable advice such as timing, clothing, indoor backup, or reliability impact.",
			},
			Keywords: []string{"天气", "下雨", "温度", "气温", "weather"},
			Addon:    true,
		},
		{
			Name:        StationDistanceAddonSkill,
			EinoSkill:   "travel-station-distance",
			Description: "Add railway-station distance and transfer convenience evaluation.",
			Prompt: `When lodging or itinerary decisions involve a railway station, evaluate the commute burden to and from the station.
Prefer recommendations that balance station access with overall trip quality.
Treat station access as an end-to-end transfer question, including luggage burden, number of transfers, likely taxi or metro dependency, and late-night arrival practicality.`,
			ToolStrategy: []string{
				"When the user mentions a railway station, evaluate station distance or transfer convenience instead of only giving generic advice.",
				"Use available rail planning results, station names, and known city structure to reason about transfer burden.",
				"If exact live local-transit or map data is unavailable, make area-level convenience judgments and say they are directional rather than exact.",
				"When station access depends on the chosen train option, align this addon with the transport comparison or trip planning result instead of evaluating in isolation.",
			},
			OutputRequirements: []string{
				"State how the recommendation performs for station access.",
				"Call out trade-offs such as closer-to-station convenience versus weaker sightseeing or neighborhood quality.",
			},
			Keywords: []string{"车站", "高铁站", "火车站", "东站", "西站", "南站", "北站", "station", "railway"},
			Addon:    true,
		},
		{
			Name:        AirportDistanceAddonSkill,
			EinoSkill:   "travel-airport-distance",
			Description: "Add airport distance and airport-transfer convenience evaluation.",
			Prompt: `When lodging or itinerary decisions involve an airport, evaluate airport transfer convenience and likely travel burden.
Treat airport access as an end-to-end transfer problem, including terminal reachability, early or late flight timing, luggage burden, and sensitivity to traffic or weather.`,
			ToolStrategy: []string{
				"When the user mentions an airport, include airport transfer convenience in the recommendation.",
				"When weather may affect airport access or reliability, combine this addon with weather signals before finalizing advice.",
				"Use live aviation or airport tools when available for operational context, but avoid inventing exact transfer times or flight status when they are not.",
				"If only coarse location context is available, provide area-level airport-access guidance rather than fabricated exact distances.",
			},
			OutputRequirements: []string{
				"State how the recommendation performs for airport access.",
				"Highlight any risk factors such as rush-hour traffic, very early departures, or multi-transfer burden.",
			},
			Keywords: []string{"机场", "airport", "terminal", "航站楼"},
			Addon:    true,
		},
		{
			Name:        BudgetControlAddonSkill,
			EinoSkill:   "travel-budget-control",
			Description: "Add budget-awareness to recommendations and comparisons.",
			Prompt: `Treat budget as a hard constraint when the user clearly states it.
Prefer options that fit the budget while preserving core convenience requirements.
When the user does not give an exact budget, infer only the price sensitivity level and avoid pretending to know a hard cap.`,
			ToolStrategy: []string{
				"When budget is explicit, filter or frame recommendations by price sensitivity.",
				"Use live prices only when the relevant hotel, rail, or aviation tools are available; otherwise reason in relative cost bands such as budget, mid-range, or premium.",
				"Do not let budget silently erase critical convenience constraints; explain the trade-off when the cheapest option increases transfer burden or reduces trip quality.",
				"If the user asks for the cheapest feasible rail plan, coordinate with the ticket-planning tools and validated live candidates when available.",
			},
			OutputRequirements: []string{
				"Call out whether the recommendation is budget-friendly or a trade-off against convenience.",
				"Differentiate between confirmed live pricing and general price-level guidance.",
			},
			Keywords: []string{"预算", "便宜", "省钱", "价格", "cost", "budget", "cheap"},
			Addon:    true,
		},
	}
}
