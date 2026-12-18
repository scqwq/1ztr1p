package journey

import "slices"

var cityFields = []string{"hotel", "budget", "interests", "pace", "earliest_out", "late_start", "hotel_cost", "local_cost", "lodgings", "baggage", "arrival_minutes", "access_minutes", "boarding_minutes"}

type CityConditions struct {
	Hotel       string `json:"hotel,omitempty"`
	Budget      int    `json:"budget,omitempty"`
	Interests   string `json:"interests,omitempty"`
	Pace        string `json:"pace,omitempty"`
	EarliestOut string `json:"earliest_out,omitempty"`
	LateStart   bool   `json:"late_start,omitempty"`
	HotelCost   int    `json:"hotel_cost,omitempty"`
	LocalCost   int    `json:"local_cost,omitempty"`
}

func (v Visit) Conditions() CityConditions {
	return CityConditions{
		Hotel: v.Hotel, Budget: v.Budget, Interests: v.Interests, Pace: v.Pace,
		EarliestOut: v.EarliestOut, LateStart: v.LateStart, HotelCost: v.LodgingCost(), LocalCost: v.LocalCost,
	}
}

func (v Visit) FixedLodging() bool { return v.LodgingMode == "place" || v.LodgingMode == "manual" }

// CityLocks also protects a confirmed location independently of preference priority.
func (v Visit) CityLocks(respect bool) []string {
	locked := make([]string, 0, len(cityFields))
	set := v.ExplicitFields
	if respect && set == nil {
		legacy := map[string]bool{
			"hotel": v.Hotel != "", "budget": v.Budget != 0, "interests": v.Interests != "",
			"pace": v.Pace != "", "earliest_out": v.EarliestOut != "", "late_start": v.LateStart,
			"hotel_cost": v.HotelCost != 0, "local_cost": v.LocalCost != 0,
			"lodgings": len(v.Lodgings) > 0, "baggage": len(v.Baggage) > 0, "arrival_minutes": v.ArrivalMinutes != 0,
			"access_minutes": v.AccessMinutes != 0, "boarding_minutes": v.BoardingMinutes != 0,
		}
		for _, field := range cityFields {
			if legacy[field] {
				set = append(set, field)
			}
		}
	}
	for _, field := range cityFields {
		if field == "hotel" && v.FixedLodging() || respect && slices.Contains(set, field) {
			locked = append(locked, field)
		}
	}
	return locked
}
