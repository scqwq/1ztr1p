package skill

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/cloudwego/eino/schema"
)

type runtimeTemplateContextKey struct{}

var (
	travelTimePatterns = []*regexp.Regexp{
		regexp.MustCompile(`\d{4}[-/年]\d{1,2}[-/月]\d{1,2}(?:日|号)?`),
		regexp.MustCompile(`\d{1,2}月\d{1,2}(?:日|号)`),
		regexp.MustCompile(`今天|明天|后天|本周末|下周末|周末|节假日|国庆|五一|春节|暑假|寒假`),
	}
	destinationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?:去|到|飞往|前往|抵达)([\p{Han}A-Za-z]{2,20})`),
		regexp.MustCompile(`(?:在)([\p{Han}A-Za-z]{2,20})(?:看天气|查天气|天气|下雨|温度|气温)`),
	}
	stationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`([\p{Han}A-Za-z]{2,20}(?:站|高铁站|火车站))`),
	}
	airportPatterns = []*regexp.Regexp{
		regexp.MustCompile(`([\p{Han}A-Za-z]{2,20}(?:机场|航站楼|T\d))`),
	}
	budgetPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?:预算|控制在|不超过|人均|每晚|每人|花费|价格)[^\d]{0,6}(\d{2,6}\s*(?:元|块|rmb|RMB))`),
		regexp.MustCompile(`(\d{2,6}\s*(?:元|块|rmb|RMB))(?:以内|以下|左右)?`),
	}
)

// WithRuntimeSkillTemplateData stores best-effort runtime template data in context
// so embedded SKILL.md documents can be rendered with lightweight travel hints.
func WithRuntimeSkillTemplateData(ctx context.Context, messages []*schema.Message) context.Context {
	data := BuildRuntimeSkillTemplateData(messages)
	if len(data) == 0 {
		return ctx
	}
	return context.WithValue(ctx, runtimeTemplateContextKey{}, data)
}

func runtimeSkillTemplateDataFromContext(ctx context.Context) map[string]string {
	if ctx == nil {
		return nil
	}
	data, ok := ctx.Value(runtimeTemplateContextKey{}).(map[string]string)
	if !ok || len(data) == 0 {
		return nil
	}
	out := make(map[string]string, len(data))
	for key, value := range data {
		out[key] = value
	}
	return out
}

// BuildRuntimeSkillTemplateData extracts best-effort structured hints from the
// latest user message. It is intentionally heuristic and should only be used as
// supporting context for the selected skill, never as a source of hard facts.
func BuildRuntimeSkillTemplateData(messages []*schema.Message) map[string]string {
	request := strings.TrimSpace(latestUserText(messages))
	if request == "" {
		return nil
	}

	destination := firstNonEmpty(extractDestinationHint(request), "not explicitly provided")
	travelTime := firstNonEmpty(extractTravelTimeHint(request), "not explicitly provided")
	station := firstNonEmpty(extractFirstMatchHint(request, stationPatterns), "not explicitly provided")
	airport := firstNonEmpty(extractFirstMatchHint(request, airportPatterns), "not explicitly provided")
	budget := firstNonEmpty(extractBudgetHint(request), "not explicitly provided")
	priceSensitivity := inferPriceSensitivity(request, budget)
	transferPriority := inferTransferPriority(request)
	arrivalWindow := inferArrivalWindow(request)
	lodgingNeed := inferLodgingNeed(request)

	weatherToolMode := "prefer get-weather for current conditions, and switch to weather-forecast when the request is about upcoming travel days"
	if travelTime == "not explicitly provided" {
		weatherToolMode = "keep weather guidance lightweight unless the user clearly asks for current conditions or provides travel timing"
	}

	stationAccessMode := "reason about station access at area level unless validated local transit or map data is available"
	if station != "not explicitly provided" {
		stationAccessMode = "anchor the recommendation to the mentioned station and explain luggage burden, transfer count, and late-arrival practicality"
	}

	airportAccessMode := "reason about airport access at area level unless live aviation or trusted local transfer data is available"
	if airport != "not explicitly provided" {
		airportAccessMode = "anchor the recommendation to the mentioned airport or terminal and explain timing, traffic, luggage, and reliability risk"
	}

	budgetMode := "use relative price bands unless live hotel, rail, or aviation pricing is available"
	if budget != "not explicitly provided" {
		budgetMode = "treat the extracted budget hint as a likely hard or soft cap, then preserve critical convenience constraints while staying near it"
	}

	return map[string]string{
		"latest_user_request":    request,
		"destination_hint":       destination,
		"travel_time_hint":       travelTime,
		"weather_tool_mode":      weatherToolMode,
		"station_hint":           station,
		"airport_hint":           airport,
		"budget_hint":            budget,
		"price_sensitivity_hint": priceSensitivity,
		"transfer_priority_hint": transferPriority,
		"arrival_window_hint":    arrivalWindow,
		"lodging_need_hint":      lodgingNeed,
		"station_access_mode":    stationAccessMode,
		"airport_access_mode":    airportAccessMode,
		"budget_mode":            budgetMode,
	}
}

func extractDestinationHint(text string) string {
	trimmed := strings.TrimSpace(text)
	for _, pattern := range destinationPatterns {
		matches := pattern.FindStringSubmatch(trimmed)
		if len(matches) < 2 {
			continue
		}
		hint := sanitizeTravelHint(matches[1])
		if hint != "" {
			return hint
		}
	}
	return ""
}

func extractFirstMatchHint(text string, patterns []*regexp.Regexp) string {
	trimmed := strings.TrimSpace(text)
	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(trimmed)
		if len(matches) < 2 {
			continue
		}
		hint := sanitizeTravelHint(matches[1])
		if hint != "" {
			return hint
		}
	}
	return ""
}

func extractBudgetHint(text string) string {
	return extractFirstMatchHint(text, budgetPatterns)
}

func extractTravelTimeHint(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}

	parts := make([]string, 0, 4)
	for _, pattern := range travelTimePatterns {
		for _, match := range pattern.FindAllString(trimmed, -1) {
			hint := sanitizeTravelHint(match)
			if hint == "" || slices.Contains(parts, hint) {
				continue
			}
			parts = append(parts, hint)
		}
	}
	return strings.Join(parts, ", ")
}

func sanitizeTravelHint(value string) string {
	replacer := strings.NewReplacer(
		"，", "",
		",", "",
		"。", "",
		"？", "",
		"!", "",
		"！", "",
		"的", "",
	)
	cleaned := strings.TrimSpace(replacer.Replace(value))
	cleaned = strings.Trim(cleaned, " ,.;:()[]{}")
	return cleaned
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func inferPriceSensitivity(request string, budget string) string {
	switch {
	case budget != "not explicitly provided":
		return "explicit budget provided"
	case containsAnySubstring(request, []string{"便宜", "省钱", "性价比", "预算", "划算", "别太贵", "经济型"}):
		return "price sensitive"
	case containsAnySubstring(request, []string{"高端", "舒服", "品质", "豪华", "五星"}):
		return "comfort or quality sensitive"
	default:
		return "not explicitly provided"
	}
}

func inferTransferPriority(request string) string {
	switch {
	case containsAnySubstring(request, []string{"方便", "近", "少折腾", "少换乘", "直达", "拖行李", "带娃", "老人"}):
		return "high transfer convenience priority"
	case containsAnySubstring(request, []string{"无所谓", "远一点也行", "便宜就行"}):
		return "transfer convenience is a secondary concern"
	default:
		return "not explicitly provided"
	}
}

func inferArrivalWindow(request string) string {
	switch {
	case containsAnySubstring(request, []string{"凌晨", "早班机", "早航班", "很晚", "晚点到", "夜里", "红眼"}):
		return "sensitive arrival or departure window mentioned"
	case containsAnySubstring(request, []string{"上午", "中午", "下午", "晚上"}):
		return "broad arrival timing mentioned"
	default:
		return "not explicitly provided"
	}
}

func inferLodgingNeed(request string) string {
	switch {
	case containsAnySubstring(request, []string{"住哪", "酒店", "住宿", "民宿", "入住"}):
		return "lodging decision is explicitly part of the request"
	default:
		return "lodging need is not explicit"
	}
}

func containsAnySubstring(text string, needles []string) bool {
	lower := strings.ToLower(text)
	for _, needle := range needles {
		if strings.Contains(lower, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}
