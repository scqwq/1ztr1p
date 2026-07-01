package addon

import "github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"

const (
	WeatherAddonSkill         = "weather_check_addon"
	StationDistanceAddonSkill = "station_distance_addon"
	AirportDistanceAddonSkill = "airport_distance_addon"
	BudgetControlAddonSkill   = "budget_control_addon"
)

// Definitions returns the built-in addon skill catalog.
func Definitions() []catalog.Definition {
	return []catalog.Definition{
		{
			Name:        WeatherAddonSkill,
			EinoSkill:   "travel-weather-check",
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
		{
			Name:        StationDistanceAddonSkill,
			EinoSkill:   "travel-station-distance",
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
		{
			Name:        AirportDistanceAddonSkill,
			EinoSkill:   "travel-airport-distance",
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
		{
			Name:        BudgetControlAddonSkill,
			EinoSkill:   "travel-budget-control",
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
}
