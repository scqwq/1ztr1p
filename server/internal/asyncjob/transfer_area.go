package asyncjob

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

var singleTrain = regexp.MustCompile(`(?i)^[a-z]?[0-9]+$`)

func verifyTransferArea(ctx context.Context, result string, area []model.GeoPoint, lookup func(context.Context, string) (model.GeoPoint, bool)) (string, error) {
	choices, err := ParseTicketChoices(result)
	if err != nil {
		return "", err
	}
	cache := make(map[string]*model.GeoPoint)
	resolve := func(name string) (*model.GeoPoint, bool) {
		if p, ok := cache[name]; ok {
			return p, p != nil
		}
		if lookup != nil && ctx.Err() == nil {
			if p, ok := lookup(ctx, name); ok && p.Valid() {
				cache[name] = &p
				return &p, true
			}
		}
		cache[name] = nil
		return nil, false
	}

	filtered := choices.Choices[:0]
	for _, choice := range choices.Choices {
		if transfersInside(choice, area, resolve) {
			filtered = append(filtered, choice)
		}
	}
	if len(filtered) == 0 {
		return "", errors.New("没有换乘站范围通过校验的方案。请扩大选区，或配置地图搜索 Key 后重试。")
	}
	choices.Choices = filtered
	encoded, err := json.Marshal(choices)
	if err != nil {
		return "", err
	}
	return "已校验换乘站范围。\n\n" + "```json ticket_choices\n" + string(encoded) + "\n```", nil
}

func transfersInside(choice TicketChoice, area []model.GeoPoint, resolve func(string) (*model.GeoPoint, bool)) bool {
	if len(choice.Segments) == 0 {
		return singleTrain.MatchString(strings.TrimSpace(choice.TrainNumber))
	}
	first := choice.Segments[0]
	last := choice.Segments[len(choice.Segments)-1]
	if !sameStation(first.From, choice.Dest) || !sameStation(last.To, choice.Arrival) {
		return false
	}
	for i, segment := range choice.Segments[1:] {
		previous := choice.Segments[i]
		if !sameStation(previous.To, segment.From) {
			return false
		}
		point, found := resolve(strings.TrimSpace(segment.From))
		if !found || !model.PointInTransferArea(area, *point) {
			return false
		}
	}
	return true
}

func sameStation(a, b string) bool {
	normalize := func(name string) string { return strings.TrimSuffix(strings.TrimSpace(name), "站") }
	return normalize(a) != "" && normalize(a) == normalize(b)
}
