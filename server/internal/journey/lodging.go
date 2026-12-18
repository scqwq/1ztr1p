package journey

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type LodgingStay struct {
	ID              string          `json:"id"`
	From            string          `json:"from,omitempty" jsonschema_description:"Check-in date in YYYY-MM-DD"`
	To              string          `json:"to,omitempty" jsonschema_description:"Check-out date in YYYY-MM-DD"`
	Hotel           string          `json:"hotel,omitempty"`
	LodgingMode     string          `json:"lodging_mode,omitempty" enums:"place,area,manual"`
	HotelAddress    string          `json:"hotel_address,omitempty"`
	HotelPOI        string          `json:"hotel_poi,omitempty"`
	HotelPoint      *model.GeoPoint `json:"hotel_point,omitempty"`
	CheckIn         string          `json:"check_in,omitempty"`
	CheckOut        string          `json:"check_out,omitempty"`
	Cost            int             `json:"cost,omitempty"`
	TransferMinutes int             `json:"transfer_minutes,omitempty" jsonschema_description:"Minutes from the preceding hotel if changing hotels on the same date"`
}

type BaggageDay struct {
	Date          string          `json:"date"`
	Mode          string          `json:"mode" enums:"carry,store,undecided"`
	LodgingID     string          `json:"lodging_id,omitempty"`
	Location      string          `json:"location,omitempty"`
	Address       string          `json:"address,omitempty"`
	Point         *model.GeoPoint `json:"point,omitempty"`
	DropAt        string          `json:"drop_at,omitempty"`
	PickupAt      string          `json:"pickup_at,omitempty"`
	DropMinutes   int             `json:"drop_minutes,omitempty"`
	PickupMinutes int             `json:"pickup_minutes,omitempty"`
}

func (s LodgingStay) Fixed() bool { return s.LodgingMode == "place" || s.LodgingMode == "manual" }

func datePart(stamp string) string {
	date, _, _ := strings.Cut(stamp, "T")
	return date
}

func (v Visit) LodgingOn(date string, leaving bool) (LodgingStay, bool) {
	if v.Lodgings == nil {
		if v.Hotel == "" && !v.FixedLodging() {
			return LodgingStay{}, false
		}
		return LodgingStay{ID: "legacy", From: datePart(v.Arrive), To: datePart(v.Leave), Hotel: v.Hotel,
			LodgingMode: v.LodgingMode, HotelAddress: v.HotelAddress, HotelPOI: v.HotelPOI,
			HotelPoint: v.HotelPoint, CheckIn: v.CheckIn, CheckOut: v.CheckOut, Cost: v.HotelCost}, true
	}
	for _, s := range v.Lodgings {
		if leaving && s.To == date && date != "" {
			return s, true
		}
	}
	for _, s := range v.Lodgings {
		if (s.From == "" || date >= s.From) && (s.To == "" || date < s.To || leaving && date == s.To) {
			return s, true
		}
	}
	return LodgingStay{}, false
}

func (v Visit) BaggageOn(date string) BaggageDay {
	for _, plan := range v.Baggage {
		if plan.Date == date {
			return plan
		}
	}
	return BaggageDay{Date: date, Mode: "undecided"}
}

func (v Visit) BaggagePoint(plan BaggageDay) *model.GeoPoint {
	if plan.LodgingID != "" {
		for _, s := range v.Lodgings {
			if s.ID == plan.LodgingID && s.Fixed() {
				return s.HotelPoint
			}
		}
		if v.Lodgings == nil && v.FixedLodging() && plan.LodgingID == "legacy" {
			return v.HotelPoint
		}
		return nil
	}
	return plan.Point
}

func (v Visit) LodgingCost() int {
	if v.Lodgings == nil {
		return v.HotelCost
	}
	sum := 0
	for _, s := range v.Lodgings {
		sum += s.Cost
	}
	return sum
}

func validDate(date string) bool {
	_, err := time.Parse(time.DateOnly, date)
	return err == nil
}

func validClock(clock string) bool {
	if clock == "" {
		return true
	}
	parsed, err := time.Parse("15:04", clock)
	return err == nil && parsed.Format("15:04") == clock
}

func (v Visit) validateLodgingPlan() error {
	if len(v.Lodgings) > 32 || len(v.Baggage) > 366 {
		return errors.New("住宿或行李安排过多")
	}
	begin, end := datePart(v.Arrive), datePart(v.Leave)
	ids := make(map[string]bool)
	stays := slices.Clone(v.Lodgings)
	slices.SortStableFunc(stays, func(a, b LodgingStay) int { return strings.Compare(a.From, b.From) })
	previous := ""
	for _, s := range stays {
		if s.ID == "" || len(s.ID) > 64 || ids[s.ID] ||
			len(stays) > 1 && (s.From == "" || s.To == "") ||
			s.From != "" && (!validDate(s.From) || s.From < begin || end != "" && s.From > end) ||
			s.To != "" && (!validDate(s.To) || s.To < begin || end != "" && s.To > end) ||
			s.To != "" && s.From != "" && s.To < s.From || previous != "" && s.From < previous {
			return errors.New("请核对住宿日期，换宿当天可以退房后入住下一家")
		}
		if err := validateLodgingLocation(s.LodgingMode, s.Hotel, s.HotelAddress, s.HotelPOI, s.HotelPoint); err != nil {
			return err
		}
		if !validClock(s.CheckIn) || !validClock(s.CheckOut) || s.Cost < 0 || s.Cost > 10000000 || s.TransferMinutes < 0 || s.TransferMinutes > 1440 {
			return errors.New("住宿时间或费用无效")
		}
		ids[s.ID], previous = true, s.To
	}
	seen := make(map[string]bool)
	for _, b := range v.Baggage {
		if !validDate(b.Date) || seen[b.Date] || b.Date < begin || end != "" && b.Date > end ||
			!slices.Contains([]string{"carry", "store", "undecided"}, b.Mode) {
			return errors.New("请核对行李安排的日期和方式")
		}
		seen[b.Date] = true
		if b.Mode != "store" {
			continue
		}
		if b.LodgingID != "" && !ids[b.LodgingID] && !(v.Lodgings == nil && b.LodgingID == "legacy") ||
			len(b.Location) > 300 || len(b.Address) > 600 || b.Point != nil && !pointKnown(b.Point) ||
			!validClock(b.DropAt) || !validClock(b.PickupAt) || b.DropAt != "" && b.PickupAt != "" && b.DropAt >= b.PickupAt ||
			b.DropMinutes < 0 || b.PickupMinutes < 0 || b.DropMinutes > 1440 || b.PickupMinutes > 1440 {
			return errors.New("请核对寄存地点、时间和用时")
		}
	}
	return nil
}

func validateLodgingLocation(mode, hotel, address, poi string, point *model.GeoPoint) error {
	if !slices.Contains([]string{"", "place", "area", "manual"}, mode) ||
		len(address) > 600 || len(poi) > 160 || point != nil && !point.Valid() {
		return errors.New("住宿位置无效")
	}
	if mode == "place" && (hotel == "" || address == "" || poi == "" || !pointKnown(point)) {
		return errors.New("请选择包含地址的住宿地点")
	}
	if mode == "area" && (hotel == "" || point != nil || address != "" || poi != "") ||
		mode == "manual" && (address == "" && !pointKnown(point) || poi != "") {
		return errors.New("请填写住宿区域、详细地址或选择地图位置")
	}
	return nil
}
