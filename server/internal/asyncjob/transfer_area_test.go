package asyncjob

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

func TestVerifyTransferAreaExcludesOutsideAndUnknownStations(t *testing.T) {
	area := []model.GeoPoint{{Lng: 116, Lat: 40}, {Lng: 117, Lat: 41}, {Lng: 118, Lat: 40}, {Lng: 117, Lat: 39}}
	if !model.ValidTransferArea(area) {
		t.Fatal("expected a valid transfer area")
	}
	via := func(station string) TicketChoice {
		return TicketChoice{
			Dest: "甲站", Arrival: "乙站", Time: "08:00–12:00",
			Segments: []TicketSegment{{From: "甲站", To: station, TrainNumber: "G101"}, {From: station, To: "乙站", TrainNumber: "G202"}},
		}
	}
	input := TicketChoices{Choices: []TicketChoice{via("框内站"), via("边界站"), via("框外站"), via("未知站"), {
		Dest: "甲站", Arrival: "乙站", Time: "08:00–12:00", TrainNumber: "G303",
	}}}
	payload, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	result, err := verifyTransferArea(context.Background(), "应删除的未校验说明\n```json ticket_choices\n"+string(payload)+"\n```", area,
		func(_ context.Context, name string) (model.GeoPoint, bool) {
			if name == "框内站" {
				return model.GeoPoint{Lng: 117, Lat: 40}, true
			}
			if name == "边界站" {
				return model.GeoPoint{Lng: 117.5, Lat: 40.5}, true
			}
			return model.GeoPoint{Lng: 119, Lat: 40}, name == "框外站"
		})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"框内站", "边界站", "G303"} {
		if !strings.Contains(result, expected) {
			t.Errorf("expected to retain %s: %s", expected, result)
		}
	}
	for _, rejected := range []string{"框外站", "未知站", "未校验说明"} {
		if strings.Contains(result, rejected) {
			t.Errorf("expected to exclude %s: %s", rejected, result)
		}
	}
}
