package journey

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type VisitReview struct {
	Check
	LatestCheckout     string            `json:"latest_checkout,omitempty"`
	AccessMinutes      int               `json:"access_minutes,omitempty"`
	Estimated          bool              `json:"estimated,omitempty"`
	KnownCost          int               `json:"known_cost"`
	TerminalBy         string            `json:"terminal_by,omitempty"`
	LeaveForTerminalBy string            `json:"leave_for_terminal_by,omitempty"`
	PickupBy           string            `json:"pickup_by,omitempty"`
	LodgingTransfers   []LodgingTransfer `json:"lodging_transfers,omitempty"`
}

type LodgingTransfer struct {
	FromID    string `json:"from_id"`
	ToID      string `json:"to_id"`
	Date      string `json:"date"`
	Minutes   int    `json:"minutes,omitempty"`
	Estimated bool   `json:"estimated,omitempty"`
}

func pointKnown(p *model.GeoPoint) bool { return p != nil && p.Valid() && (p.Lat != 0 || p.Lng != 0) }
func TravelEstimate(a, b *model.GeoPoint) int {
	if !pointKnown(a) || !pointKnown(b) {
		return 0
	}
	km := distance(*a, *b)
	if km < 0.1 {
		return 1
	}
	if km < 1 {
		return int(math.Ceil(km / 4.0 * 60))
	}
	return 10 + int(math.Ceil(km/20*60))
}
func parseClock(date, value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	t, _ := time.ParseInLocation(wallTimeLayout, date+"T"+value, localTime)
	return t
}
func (c CityContext) Review() VisitReview {
	v := c.Visit
	r := VisitReview{Check: Check{Valid: true}, KnownCost: v.LodgingCost() + v.LocalCost}
	reject := func(code, msg, date string) { r.reject(Issue{Code: code, Message: msg, Date: date}) }
	if err := c.validateInputs(); err != nil {
		reject("visit_inputs", err.Error(), "")
	}
	start, _ := time.ParseInLocation(wallTimeLayout, v.Arrive, localTime)
	end, _ := time.ParseInLocation(wallTimeLayout, v.Leave, localTime)
	legacy := v.Lodgings == nil && v.Baggage == nil
	hasLodging := v.Hotel != "" || v.FixedLodging()
	if c.Arrival != nil && c.Arrival.Time.After(start) {
		start = c.Arrival.Time.In(localTime)
	}
	if c.Departure != nil && (end.IsZero() || c.Departure.Time.Before(end)) {
		end = c.Departure.Time.In(localTime)
	}
	if !start.IsZero() && !end.IsZero() && !start.Before(end) {
		reject("stay_window", "抵达和离开时间没有可用间隔", "")
	}
	scheduleStart := start
	if legacy && hasLodging && v.HotelCost == 0 {
		r.warn("请向住宿方确认住宿总费。")
	}
	if legacy && hasLodging && !pointKnown(v.HotelPoint) {
		r.warn("请确认住宿门店和地址，再核对接驳用时。")
	}
	if v.LocalCost == 0 {
		r.warn("请预留市内交通费。")
	}
	if !legacy {
		r.LodgingTransfers = v.lodgingTransfers()
		for _, stay := range v.Lodgings {
			if stay.Cost == 0 {
				r.warn("请向各住宿方确认费用。")
			}
			if !stay.Fixed() || !pointKnown(stay.HotelPoint) {
				r.warn("请确认住宿门店和地址，再核对接驳用时。")
			}
		}
		if c.Arrival != nil {
			start = c.reviewArrival(start, &r)
		}
	}
	if legacy && c.Arrival != nil && hasLodging {
		minutes := v.ArrivalMinutes
		if minutes == 0 {
			minutes = TravelEstimate(c.Arrival.Terminal.Point, v.HotelPoint)
			if minutes > 0 {
				r.warn("到站至住宿用时为估算")
			}
		}
		if minutes == 0 {
			r.warn("请在出发前确认到站至住宿的用时。")
		} else {
			ready := c.Arrival.Time.In(localTime).Add(time.Duration(minutes+20) * time.Minute)
			if ready.After(start) {
				start = ready
			}
			if ready.Before(parseClock(ready.Format(time.DateOnly), v.CheckIn)) {
				r.warn("早于入住时间，请核实能否寄存行李")
			}
		}
	}
	var latest time.Time
	var terminalBy time.Time
	if c.Departure != nil {
		departure := c.Departure.Time.In(localTime)
		buffer := v.BoardingMinutes
		if buffer == 0 {
			buffer = 45
			if c.Departure.Mode == Flight {
				buffer = 120
			}
		}
		deadline := departure.Add(-time.Duration(buffer) * time.Minute)
		terminalBy = deadline
		r.TerminalBy = deadline.Format(wallTimeLayout)
		if end.IsZero() || deadline.Before(end) {
			end = deadline
		}
		if legacy && hasLodging {
			r.AccessMinutes = v.AccessMinutes
			if r.AccessMinutes == 0 {
				r.AccessMinutes = TravelEstimate(v.HotelPoint, c.Departure.Terminal.Point)
				r.Estimated = r.AccessMinutes > 0
				if r.Estimated {
					r.warn("住宿至车站或机场用时按位置估算，出发前请复核")
				}
			}
			if r.AccessMinutes == 0 {
				r.warn("请确认住宿至车站或机场的用时，并预留候车时间。")
				if earliest := parseClock(departure.Format(time.DateOnly), v.EarliestOut); !earliest.IsZero() && !deadline.After(earliest) {
					reject("early_checkout", "候车或安检时间与最早出门要求冲突，请到路线规划调整班次", departure.Format(time.DateOnly))
				}
			} else {
				checkout := v.CheckoutMinutes
				if checkout == 0 {
					checkout = 20
				}
				latest = deadline.Add(-time.Duration(r.AccessMinutes+checkout) * time.Minute)
				date := departure.Format(time.DateOnly)
				r.LatestCheckout = latest.Format(wallTimeLayout)
				if t := parseClock(date, v.EarliestOut); !t.IsZero() && latest.Before(t) {
					r.reject(Issue{Code: "early_checkout", Message: "需在 " + latest.Format("01-02 15:04") + " 前开始退房，早于允许出门时间。可调整住宿或在路线规划更换班次。", RequiredMinutes: buffer + checkout + r.AccessMinutes, AvailableMinutes: int(departure.Sub(t).Minutes()), Date: date})
				} else if v.LateStart && latest.Before(parseClock(date, "08:00")) {
					r.warn("此住宿需要早起，建议优先比较离站更近的住宿")
				}
				if limit := parseClock(date, v.CheckOut); !limit.IsZero() && limit.Before(latest) {
					r.warn("请在退房截止时间前退房，并核实行李寄存")
				}
			}
		}
	}
	var finalPoint *model.GeoPoint
	var finalStart, finalEnd time.Time
	departureDay := ""
	if c.Departure != nil {
		departureDay = c.Departure.Time.In(localTime).Format(time.DateOnly)
	}
	if !start.IsZero() && !end.IsZero() && !start.Before(end) {
		reject("insufficient_time", "寄存、接驳和候车后时间不足", "")
	}
	for _, d := range v.Days {
		if !start.IsZero() && d.Date < start.Format(time.DateOnly) || !end.IsZero() && d.Date > end.Format(time.DateOnly) {
			reject("outside_visit", "每日安排超出停留日期", d.Date)
		}
		if len(d.Stops) == 0 {
			r.warn("部分每日安排缺少分时地点，需核实行程衔接")
		}
		previous := v.HotelPoint
		if !legacy {
			stay, _ := v.LodgingOn(d.Date, true)
			previous = nil
			if stay.Fixed() {
				previous = stay.HotelPoint
			}
			if c.Arrival != nil && d.Date == c.Arrival.Time.In(localTime).Format(time.DateOnly) {
				if b := v.BaggageOn(d.Date); b.Mode == "store" {
					previous = v.BaggagePoint(b)
				}
			}
		}
		var previousEnd time.Time
		for _, place := range d.Stops {
			r.KnownCost += place.Cost
			if place.Cost == 0 {
				r.warn("请留意未填写的活动费用，合计只计入已知费用。")
			}
			begin, finish := parseClock(d.Date, place.Start), parseClock(d.Date, place.End)
			open, closeAt := parseClock(d.Date, place.Open), parseClock(d.Date, place.Close)
			if place.Closed {
				reject("closed", place.Name+" 当天闭馆", d.Date)
			}
			if !place.Closed && (open.IsZero() || closeAt.IsZero()) {
				r.warn("请出发前核对各活动的开放时间。")
			}
			if begin.IsZero() || finish.IsZero() {
				if place.Start != "" || place.End != "" {
					reject("invalid_time", place.Name+" 的起止时间无效", d.Date)
				} else {
					r.warn("请补充未安排时间的活动。")
				}
				continue
			}
			if !finish.After(begin) || begin.Before(start) || !end.IsZero() && finish.After(end) {
				reject("outside_visit", place.Name+" 与到离时间冲突", d.Date)
			}
			if !open.IsZero() && begin.Before(open) || !closeAt.IsZero() && finish.After(closeAt) {
				reject("opening_hours", place.Name+" 超出开放时间", d.Date)
			}
			point := &model.GeoPoint{Lng: place.Lng, Lat: place.Lat}
			minutes := TravelEstimate(previous, point)
			if minutes == 0 {
				if previous != nil || !previousEnd.IsZero() {
					r.warn("请预留地点之间的交通时间。")
				}
			} else {
				r.warn("地点间通勤按坐标估算")
			}
			if previousEnd.IsZero() {
				previousEnd = parseClock(d.Date, v.EarliestOut)
				if start.After(previousEnd) {
					previousEnd = start
				}
			}
			if !previousEnd.IsZero() && begin.Before(previousEnd.Add(time.Duration(minutes)*time.Minute)) {
				r.reject(Issue{Code: "activity_transfer", Date: d.Date, Message: fmt.Sprintf("%s 前需约 %d 分钟通勤，最早 %s 开始", place.Name, minutes, previousEnd.Add(time.Duration(minutes)*time.Minute).Format("15:04")), RequiredMinutes: minutes, AvailableMinutes: int(begin.Sub(previousEnd).Minutes())})
			}
			previous, previousEnd = point, finish
			if d.Date == departureDay {
				finalStart = begin
			}
		}
		if !previousEnd.IsZero() && !latest.IsZero() && d.Date == latest.Format(time.DateOnly) {
			minutes := TravelEstimate(previous, v.HotelPoint)
			if previousEnd.Add(time.Duration(minutes) * time.Minute).After(latest) {
				reject("last_day", "最后一天游玩后返回住宿取行李，再到车站或机场的时间不足", d.Date)
			}
		}
		if !previousEnd.IsZero() && d.Date == departureDay {
			finalPoint, finalEnd = previous, previousEnd
		}
	}
	if !legacy {
		c.Visit.reviewSchedule(scheduleStart, end, &r)
		if c.Departure != nil {
			c.reviewDeparture(terminalBy, finalPoint, finalStart, finalEnd, &r)
		}
	}
	if v.Budget > 0 && r.KnownCost > v.Budget {
		reject("budget_exceeded", fmt.Sprintf("已知费用 %d 元超过本城预算 %d 元", r.KnownCost, v.Budget), "")
	}
	return r
}

func (v Visit) lodgingTransfers() []LodgingTransfer {
	stays := slices.Clone(v.Lodgings)
	slices.SortStableFunc(stays, func(a, b LodgingStay) int { return strings.Compare(a.From, b.From) })
	var transfers []LodgingTransfer
	for i := 1; i < len(stays); i++ {
		a, b := stays[i-1], stays[i]
		if a.To == "" || a.To != b.From {
			continue
		}
		item := LodgingTransfer{FromID: a.ID, ToID: b.ID, Date: b.From, Minutes: b.TransferMinutes}
		if item.Minutes == 0 && a.Fixed() && b.Fixed() {
			item.Minutes = TravelEstimate(a.HotelPoint, b.HotelPoint)
			item.Estimated = item.Minutes > 0
		}
		transfers = append(transfers, item)
	}
	return transfers
}
func (c CityContext) reviewArrival(start time.Time, r *VisitReview) time.Time {
	v := c.Visit
	arrival := c.Arrival.Time.In(localTime)
	date := arrival.Format(time.DateOnly)
	stay, hasStay := v.LodgingOn(date, false)
	bag := v.BaggageOn(date)
	point := stay.HotelPoint
	if !stay.Fixed() {
		point = nil
	}
	if bag.Mode == "store" {
		point = v.BaggagePoint(bag)
	}
	minutes := v.ArrivalMinutes
	if minutes == 0 {
		minutes = TravelEstimate(c.Arrival.Terminal.Point, point)
		if minutes > 0 {
			r.warn("到站后的接驳按位置估算")
		} else if hasStay || bag.Mode == "store" {
			r.warn("请在出发前确认到站后的接驳用时。")
		}
	}
	ready := arrival.Add(time.Duration(minutes) * time.Minute)
	if bag.Mode == "store" {
		if drop := parseClock(date, bag.DropAt); !drop.IsZero() {
			if drop.Before(ready) {
				r.reject(Issue{Code: "baggage_drop", Date: date, Message: "预计到达寄存点时已过计划的寄存时间"})
			} else {
				ready = drop
			}
		}
		ready = ready.Add(time.Duration(bag.DropMinutes) * time.Minute)
		if pickup := parseClock(date, bag.PickupAt); !pickup.IsZero() && pickup.Before(ready) {
			r.reject(Issue{Code: "baggage_overlap", Date: date, Message: "计划取回行李时，寄存手续尚未完成"})
		}
	}
	if ready.After(start) {
		return ready
	}
	return start
}

func (c CityContext) reviewDeparture(deadline time.Time, lastPoint *model.GeoPoint, lastStart, lastEnd time.Time, r *VisitReview) {
	v := c.Visit
	date := c.Departure.Time.In(localTime).Format(time.DateOnly)
	bag := v.BaggageOn(date)
	pickup := parseClock(date, bag.PickupAt)
	retrieveBeforeLeaving := bag.Mode == "store" && !bag.pickupBefore(lastStart)
	stay, _ := v.LodgingOn(date, true)
	point := lastPoint
	if lastEnd.IsZero() && stay.Fixed() {
		point = stay.HotelPoint
	}
	if retrieveBeforeLeaving {
		point = v.BaggagePoint(bag)
	}
	minutes := v.AccessMinutes
	if minutes == 0 {
		minutes = TravelEstimate(point, c.Departure.Terminal.Point)
		r.Estimated = minutes > 0
	}
	r.AccessMinutes = minutes
	if minutes == 0 {
		r.warn("请在出发前确认离站接驳用时。")
	}
	leave := deadline.Add(-time.Duration(minutes) * time.Minute)
	if minutes > 0 {
		r.LeaveForTerminalBy = leave.Format(wallTimeLayout)
	}
	ready := lastEnd
	if retrieveBeforeLeaving {
		if !lastEnd.IsZero() {
			walk := TravelEstimate(lastPoint, point)
			if walk == 0 {
				r.warn("请确认最后一项活动到寄存点的用时。")
			}
			ready = ready.Add(time.Duration(walk) * time.Minute)
		}
		pickupBy := leave.Add(-time.Duration(bag.PickupMinutes) * time.Minute)
		if minutes > 0 {
			r.PickupBy = pickupBy.Format(wallTimeLayout)
		}
		if pickup.IsZero() {
			pickup = pickupBy
		}
		if pickup.After(pickupBy) || !ready.IsZero() && ready.After(pickup) {
			r.reject(Issue{Code: "last_day", Date: date, Message: "活动结束、取行李和离站的时间冲突"})
		}
	} else if !ready.IsZero() && ready.After(leave) {
		r.reject(Issue{Code: "last_day", Date: date, Message: "最后一个活动至车站或机场的时间不足"})
	}
	if earliest := parseClock(date, v.EarliestOut); !earliest.IsZero() && leave.Before(earliest) {
		r.reject(Issue{Code: "early_checkout", Date: date, Message: "最晚离站接驳时间早于允许出门时间"})
	}
}

func (r VisitReview) Summary() string {
	parts := []string{fmt.Sprintf("已知费用 ¥%d", r.KnownCost)}
	if r.LatestCheckout != "" {
		parts = append(parts, "最晚开始退房 "+strings.ReplaceAll(r.LatestCheckout, "T", " "))
	}
	for _, i := range r.Issues {
		parts = append(parts, i.Message)
	}
	return strings.Join(append(parts, r.Warnings...), "。")
}
