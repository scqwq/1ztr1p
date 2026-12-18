package journey

import "slices"

type LodgingChange struct {
	ID              string  `json:"id" jsonschema_description:"Use the existing lodging ID to edit it, or a new unique ID to add a stay"`
	From            *string `json:"from,omitempty" jsonschema_description:"Check-in date YYYY-MM-DD"`
	To              *string `json:"to,omitempty" jsonschema_description:"Check-out date YYYY-MM-DD"`
	Hotel           *string `json:"hotel,omitempty" jsonschema_description:"An unconfirmed accommodation name or area"`
	CheckIn         *string `json:"check_in,omitempty"`
	CheckOut        *string `json:"check_out,omitempty"`
	Cost            *int    `json:"cost,omitempty"`
	TransferMinutes *int    `json:"transfer_minutes,omitempty"`
	Remove          bool    `json:"remove,omitempty"`
}

type BaggageChange struct {
	Date          string  `json:"date"`
	Mode          *string `json:"mode,omitempty" jsonschema_description:"carry, store, or undecided"`
	LodgingID     *string `json:"lodging_id,omitempty"`
	Location      *string `json:"location,omitempty"`
	Address       *string `json:"address,omitempty"`
	DropAt        *string `json:"drop_at,omitempty"`
	PickupAt      *string `json:"pickup_at,omitempty"`
	DropMinutes   *int    `json:"drop_minutes,omitempty"`
	PickupMinutes *int    `json:"pickup_minutes,omitempty"`
}

type VisitPlanPatch struct {
	LodgingChanges  []LodgingChange `json:"lodging_changes,omitempty"`
	BaggageChanges  []BaggageChange `json:"baggage_changes,omitempty"`
	ArrivalMinutes  *int            `json:"arrival_minutes,omitempty"`
	AccessMinutes   *int            `json:"access_minutes,omitempty"`
	BoardingMinutes *int            `json:"boarding_minutes,omitempty"`
}

func setValue[T any](dest *T, next *T) {
	if next != nil {
		*dest = *next
	}
}

func (v *Visit) ApplyPlan(p VisitPlanPatch, locked []string) error {
	candidate := *v
	if len(p.LodgingChanges) > 0 && !slices.Contains(locked, "lodgings") {
		candidate.Lodgings = slices.Clone(v.Lodgings)
		if v.Lodgings == nil {
			candidate.Lodgings = []LodgingStay{}
			if stay, ok := v.LodgingOn(datePart(v.Arrive), false); ok {
				candidate.Lodgings = append(candidate.Lodgings, stay)
			}
		}
		for _, change := range p.LodgingChanges {
			i := slices.IndexFunc(candidate.Lodgings, func(s LodgingStay) bool { return s.ID == change.ID })
			if i >= 0 && candidate.Lodgings[i].Fixed() && change.Remove {
				continue
			}
			if change.Remove {
				if i >= 0 {
					candidate.Lodgings = slices.Delete(candidate.Lodgings, i, i+1)
				}
				continue
			}
			if i == -1 {
				i = len(candidate.Lodgings)
				candidate.Lodgings = append(candidate.Lodgings, LodgingStay{ID: change.ID})
			}
			s := &candidate.Lodgings[i]
			if !s.Fixed() {
				setValue(&s.Hotel, change.Hotel)
			}
			setValue(&s.From, change.From)
			setValue(&s.To, change.To)
			setValue(&s.CheckIn, change.CheckIn)
			setValue(&s.CheckOut, change.CheckOut)
			setValue(&s.Cost, change.Cost)
			setValue(&s.TransferMinutes, change.TransferMinutes)
		}
	}
	if len(p.BaggageChanges) > 0 && !slices.Contains(locked, "baggage") {
		candidate.Baggage = slices.Clone(v.Baggage)
		for _, change := range p.BaggageChanges {
			i := slices.IndexFunc(candidate.Baggage, func(b BaggageDay) bool { return b.Date == change.Date })
			if i == -1 {
				i = len(candidate.Baggage)
				candidate.Baggage = append(candidate.Baggage, BaggageDay{Date: change.Date, Mode: "undecided"})
			}
			b := &candidate.Baggage[i]
			setValue(&b.Mode, change.Mode)
			if b.Mode != "store" {
				*b = BaggageDay{Date: b.Date, Mode: b.Mode}
				continue
			}
			if change.LodgingID != nil || change.Location != nil || change.Address != nil {
				b.Point = nil
			}
			setValue(&b.LodgingID, change.LodgingID)
			setValue(&b.Location, change.Location)
			setValue(&b.Address, change.Address)
			setValue(&b.DropAt, change.DropAt)
			setValue(&b.PickupAt, change.PickupAt)
			setValue(&b.DropMinutes, change.DropMinutes)
			setValue(&b.PickupMinutes, change.PickupMinutes)
		}
	}
	if !slices.Contains(locked, "arrival_minutes") {
		setValue(&candidate.ArrivalMinutes, p.ArrivalMinutes)
	}
	if !slices.Contains(locked, "access_minutes") {
		setValue(&candidate.AccessMinutes, p.AccessMinutes)
	}
	if !slices.Contains(locked, "boarding_minutes") {
		setValue(&candidate.BoardingMinutes, p.BoardingMinutes)
	}
	if err := (CityContext{Visit: candidate}).validateInputs(); err != nil {
		return err
	}
	*v = candidate
	return nil
}
