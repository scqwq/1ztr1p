package journey

import (
	"fmt"
	"slices"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type visitEvent struct {
	name    string
	start   time.Time
	end     time.Time
	point   *model.GeoPoint
	baggage bool
}

func (b BaggageDay) pickupBefore(activityStart time.Time) bool {
	pickup := parseClock(b.Date, b.PickupAt)
	return !pickup.IsZero() && !activityStart.IsZero() &&
		!pickup.Add(time.Duration(b.PickupMinutes)*time.Minute).After(activityStart)
}

func (v Visit) reviewSchedule(start, end time.Time, r *VisitReview) {
	events := make(map[string][]visitEvent)
	for _, day := range v.Days {
		for _, stop := range day.Stops {
			begin, finish := parseClock(day.Date, stop.Start), parseClock(day.Date, stop.End)
			if begin.IsZero() || !finish.After(begin) {
				continue
			}
			events[day.Date] = append(events[day.Date], visitEvent{name: stop.Name, start: begin, end: finish,
				point: &model.GeoPoint{Lng: stop.Lng, Lat: stop.Lat}})
		}
	}
	for _, bag := range v.Baggage {
		if bag.Mode != "store" {
			continue
		}
		point := v.BaggagePoint(bag)
		for _, handling := range []struct {
			name, clock string
			minutes     int
		}{{"寄存行李", bag.DropAt, bag.DropMinutes}, {"取回行李", bag.PickupAt, bag.PickupMinutes}} {
			if at := parseClock(bag.Date, handling.clock); !at.IsZero() {
				events[bag.Date] = append(events[bag.Date], visitEvent{name: handling.name, start: at,
					end: at.Add(time.Duration(handling.minutes) * time.Minute), point: point, baggage: true})
			}
		}
	}
	for _, transfer := range r.LodgingTransfers {
		if _, ok := events[transfer.Date]; !ok {
			events[transfer.Date] = nil
		}
	}
	dates := make([]string, 0, len(events))
	for date := range events {
		dates = append(dates, date)
	}
	slices.Sort(dates)
	for _, date := range dates {
		day := events[date]
		slices.SortStableFunc(day, func(a, b visitEvent) int {
			if a.start.Equal(b.start) {
				return a.end.Compare(b.end)
			}
			return a.start.Compare(b.start)
		})
		begin := laterTime(parseClock(date, "00:00"), start)
		begin = laterTime(begin, parseClock(date, v.EarliestOut))
		finish := parseClock(date, "00:00").AddDate(0, 0, 1)
		if !end.IsZero() && end.Before(finish) {
			finish = end
		}
		r.reviewBaggageEvents(date, day, begin, finish)
		for _, transfer := range r.LodgingTransfers {
			if transfer.Date != date || transfer.Minutes <= 0 {
				continue
			}
			available := longestVisitGap(day, begin, finish)
			if available < transfer.Minutes {
				r.reject(Issue{Code: "lodging_transfer", Date: date, RequiredMinutes: transfer.Minutes, AvailableMinutes: available,
					Message: fmt.Sprintf("换宿接驳需要 %d 分钟，当天最长空档只有 %d 分钟", transfer.Minutes, available)})
			}
		}
	}
}

func (r *VisitReview) reviewBaggageEvents(date string, events []visitEvent, begin, finish time.Time) {
	var previous visitEvent
	for _, current := range events {
		if current.baggage && (current.start.Before(begin) || current.end.After(finish)) {
			r.reject(Issue{Code: "baggage_time", Date: date, Message: current.name + "超出当天可用时间"})
		}
		if !previous.end.IsZero() && (current.baggage || previous.baggage) {
			if current.start.Before(previous.end) {
				r.reject(Issue{Code: "baggage_overlap", Date: date, Message: previous.name + "与" + current.name + "时间重叠"})
			} else {
				minutes := 0
				if pointKnown(previous.point) && pointKnown(current.point) && *previous.point != *current.point {
					minutes = TravelEstimate(previous.point, current.point)
				}
				available := int(current.start.Sub(previous.end) / time.Minute)
				if minutes > available {
					r.reject(Issue{Code: "baggage_transfer", Date: date, RequiredMinutes: minutes, AvailableMinutes: available,
						Message: fmt.Sprintf("%s至%s需约 %d 分钟，只预留了 %d 分钟", previous.name, current.name, minutes, available)})
				}
			}
		}
		if current.end.After(previous.end) {
			previous = current
		}
	}
}

func laterTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func longestVisitGap(events []visitEvent, begin, finish time.Time) int {
	longest := 0
	for _, event := range events {
		if !event.start.Before(finish) {
			break
		}
		longest = max(longest, int(event.start.Sub(begin)/time.Minute))
		begin = laterTime(begin, event.end)
	}
	return max(longest, int(finish.Sub(begin)/time.Minute))
}
