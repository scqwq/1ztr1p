package tools

import (
	"context"
	"errors"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type itineraryDraft struct {
	Updates   []visitUpdate            `json:"visit_updates,omitempty" jsonschema_description:"Apply only explicit changes to an existing visit by ID"`
	Transfers []journey.TransferChoice `json:"transfer_cities,omitempty"`
	Title     *string                  `json:"title,omitempty"`
	Origin    *string                  `json:"origin,omitempty" jsonschema_description:"Chinese city name or catalog ID"`
	DepartAt  *string                  `json:"depart_at,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	Return    *bool                    `json:"return,omitempty"`
	ReturnBy  *string                  `json:"return_by,omitempty" jsonschema_description:"depart for earliest return departure; arrive for latest home arrival"`
	ReturnAt  *string                  `json:"return_at,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	HourValue *int                     `json:"hour_value,omitempty" jsonschema_description:"CNY paid to save one hour"`
	Visits    []journey.Visit          `json:"visits,omitempty" jsonschema_description:"Entire ordered list only when changing cities. Retain existing visit IDs. Use visit_updates for targeted edits."`
}

type visitUpdate struct {
	VisitID string `json:"visit_id"`
	journey.VisitPlanPatch
	Days        []journey.Day `json:"days,omitempty" jsonschema_description:"Only the days to add or replace, keyed by date"`
	Budget      *int          `json:"budget,omitempty"`
	Arrive      *string       `json:"arrive,omitempty"`
	Leave       *string       `json:"leave,omitempty"`
	Interests   *string       `json:"interests,omitempty"`
	Pace        *string       `json:"pace,omitempty"`
	EarliestOut *string       `json:"earliest_out,omitempty"`
	LateStart   *bool         `json:"late_start,omitempty"`
}

func copyIfSet[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}

func NewJourneyProposalTool() (tool.InvokableTool, error) {
	return utils.InferTool("propose_journey", "Preview a new or revised itinerary. Use visit_updates for targeted changes, including lodging and baggage. The user confirms the preview.", func(ctx context.Context, d itineraryDraft) (string, error) {
		turn := journey.DraftFrom(ctx)
		if turn == nil || turn.City != nil {
			return "", errors.New("请先在对话中选择新行程或载入行程")
		}
		turn.Lock()
		defer turn.Unlock()
		w := journey.Workspace{HourValue: 40}
		if turn.Next != nil {
			w = turn.Next.Clone()
		} else if turn.Base != nil {
			w = turn.Base.Clone()
		}
		copyIfSet(&w.Title, d.Title)
		copyIfSet(&w.Origin, d.Origin)
		copyIfSet(&w.DepartAt, d.DepartAt)
		copyIfSet(&w.Return, d.Return)
		copyIfSet(&w.ReturnAt, d.ReturnAt)
		copyIfSet(&w.ReturnBy, d.ReturnBy)
		copyIfSet(&w.HourValue, d.HourValue)
		if d.Visits != nil {
			for i := range d.Visits {
				next := &d.Visits[i]
				if city, ok := journey.CityByName(next.City); ok {
					next.City = city.ID
				}
				if old, ok := w.Visit(next.ID); ok && (next.City == "" || old.City == next.City) {
					next.City = old.City
					if next.Arrive == "" {
						next.Arrive = old.Arrive
					}
					if next.Leave == "" {
						next.Leave = old.Leave
					}
					if next.Days == nil {
						next.Days = old.Days
					}
					next.ExplicitFields = old.ExplicitFields
					next.Lodgings, next.Baggage = old.Lodgings, old.Baggage
					next.Hotel, next.HotelPoint, next.HotelCost = old.Hotel, old.HotelPoint, old.HotelCost
					next.LodgingMode, next.HotelPOI, next.HotelAddress = old.LodgingMode, old.HotelPOI, old.HotelAddress
					next.CheckIn, next.CheckOut, next.CheckoutMinutes = old.CheckIn, old.CheckOut, old.CheckoutMinutes
					next.ArrivalMinutes, next.AccessMinutes, next.BoardingMinutes = old.ArrivalMinutes, old.AccessMinutes, old.BoardingMinutes
					continue
				}
				next.LodgingMode, next.HotelPOI, next.HotelAddress, next.HotelPoint = "", "", "", nil
				for i := range next.Lodgings {
					s := &next.Lodgings[i]
					s.LodgingMode, s.HotelPOI, s.HotelAddress, s.HotelPoint = "", "", "", nil
				}
				for i := range next.Baggage {
					next.Baggage[i].Point = nil
				}
			}
			w.Visits = d.Visits
		}
		for _, update := range d.Updates {
			v, ok := w.Visit(update.VisitID)
			if !ok {
				return "", errors.New("找不到要修改的停留")
			}
			copyIfSet(&v.Budget, update.Budget)
			copyIfSet(&v.Arrive, update.Arrive)
			copyIfSet(&v.Leave, update.Leave)
			copyIfSet(&v.Interests, update.Interests)
			copyIfSet(&v.Pace, update.Pace)
			copyIfSet(&v.EarliestOut, update.EarliestOut)
			copyIfSet(&v.LateStart, update.LateStart)
			v.Days = mergeDays(v.Days, update.Days)
			if err := v.ApplyPlan(update.VisitPlanPatch, nil); err != nil {
				return "", err
			}
		}
		if err := w.Normalize(); err != nil {
			return "", err
		}
		turn.Next = &w
		if d.Transfers != nil {
			turn.Transfers = d.Transfers
		}
		return "预览已准备，请用户查看差异后点击确认。", nil
	})
}
