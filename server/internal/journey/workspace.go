package journey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Wall times use Beijing time in YYYY-MM-DDTHH:MM. Empty fields are valid in an unfinished itinerary.
type Workspace struct {
	Title     string                  `json:"title"`
	Origin    string                  `json:"origin,omitempty"`
	DepartAt  string                  `json:"depart_at,omitempty"`
	Return    bool                    `json:"return,omitempty"`
	ReturnAt  string                  `json:"return_at,omitempty"`
	ReturnBy  string                  `json:"return_by,omitempty"`
	HourValue int                     `json:"hour_value"`
	Visits    []Visit                 `json:"visits"`
	Routes    map[string]SegmentPrefs `json:"routes,omitempty"`
	Tickets   map[string]Option       `json:"tickets,omitempty"`
}
type SegmentPrefs struct {
	Preferences
	ExplicitFields []string         `json:"explicit_fields"`
	Earliest       string           `json:"earliest,omitempty"`
	Latest         string           `json:"latest,omitempty"`
	Date           string           `json:"date,omitempty"`
	Transport      Transport        `json:"transport,omitempty"`
	Order          string           `json:"order,omitempty"`
	Transfer       bool             `json:"transfer,omitempty"`
	Via            string           `json:"via,omitempty"`
	Boundaries     []string         `json:"boundaries,omitempty"`
	Area           []model.GeoPoint `json:"area,omitempty"`
	Notes          string           `json:"notes,omitempty"`
}
type Visit struct {
	Lodgings        []LodgingStay   `json:"lodgings"`
	Baggage         []BaggageDay    `json:"baggage"`
	Pace            string          `json:"pace,omitempty"`
	EarliestOut     string          `json:"earliest_out,omitempty"`
	LateStart       bool            `json:"late_start,omitempty"`
	CheckIn         string          `json:"check_in,omitempty"`
	CheckOut        string          `json:"check_out,omitempty"`
	BoardingMinutes int             `json:"boarding_minutes,omitempty"`
	CheckoutMinutes int             `json:"checkout_minutes,omitempty"`
	AccessMinutes   int             `json:"access_minutes,omitempty"`
	ArrivalMinutes  int             `json:"arrival_minutes,omitempty"`
	HotelCost       int             `json:"hotel_cost,omitempty"`
	LocalCost       int             `json:"local_cost,omitempty"`
	HotelPoint      *model.GeoPoint `json:"hotel_point,omitempty"`
	LodgingMode     string          `json:"lodging_mode,omitempty" enums:"place,area,manual"`
	HotelAddress    string          `json:"hotel_address,omitempty"`
	HotelPOI        string          `json:"hotel_poi,omitempty"`
	ExplicitFields  []string        `json:"explicit_fields"`
	ID              string          `json:"id"`
	City            string          `json:"city"`
	Arrive          string          `json:"arrive,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	Leave           string          `json:"leave,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	Budget          int             `json:"budget,omitempty"`
	Interests       string          `json:"interests,omitempty"`
	Hotel           string          `json:"hotel,omitempty"`
	Days            []Day           `json:"days,omitempty"`
}
type Day struct {
	Date  string  `json:"date"`
	Plan  string  `json:"plan"`
	Stops []Place `json:"stops,omitempty"`
}
type Place struct {
	Start   string  `json:"start,omitempty"`
	End     string  `json:"end,omitempty"`
	Open    string  `json:"open,omitempty"`
	Close   string  `json:"close,omitempty"`
	Closed  bool    `json:"closed,omitempty"`
	Cost    int     `json:"cost,omitempty"`
	Name    string  `json:"name"`
	Address string  `json:"address,omitempty" jsonschema_description:"Verified address from a place tool when available"`
	Notes   string  `json:"notes,omitempty" jsonschema_description:"Short activity-specific instructions or reservation details, when known"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
}
type Record struct {
	NextAgentWriteAt *time.Time `json:"next_agent_write_at,omitempty"`
	ID               uuid.UUID  `json:"id"`
	Revision         int64      `json:"revision"`
	Workspace        Workspace  `json:"workspace"`
}

func (w Workspace) Clone() Workspace {
	// Workspaces contain nested maps and slices shared with the immutable review snapshot.
	data, _ := json.Marshal(w)
	var copy Workspace
	_ = json.Unmarshal(data, &copy)
	return copy
}
func (w *Workspace) Visit(id string) (*Visit, bool) {
	for i := range w.Visits {
		if w.Visits[i].ID == id {
			return &w.Visits[i], true
		}
	}
	return nil, false
}
func (w *Workspace) Normalize() error {
	w.Title = strings.TrimSpace(w.Title)
	if w.Title == "" {
		w.Title = "未命名行程"
	}
	if len(w.Title) > 240 || len(w.Visits) > 60 || len(w.Tickets) > 61 || w.HourValue < 0 || w.HourValue > 10000 {
		return errors.New("行程名称、城市数量或时间估值超出范围")
	}
	if w.ReturnBy != "" && w.ReturnBy != "depart" && w.ReturnBy != "arrive" {
		return errors.New("请选择返程时间类型")
	}
	if !w.Return {
		w.ReturnAt = ""
		w.ReturnBy = ""
	}
	if w.Origin != "" {
		c, ok := resolveCity(w.Origin)
		if !ok {
			return errors.New("出发城市不在目录中")
		}
		w.Origin = c.ID
	}
	previous := ""
	checkTime := func(value string) error {
		if value == "" {
			return nil
		}
		if _, err := time.Parse(wallTimeLayout, value); err != nil {
			return errors.New("请将行程时间填写到分钟")
		}
		if previous != "" && value < previous {
			return errors.New("请检查各站抵达、离开和返程的先后顺序")
		}
		previous = value
		return nil
	}
	if err := checkTime(w.DepartAt); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := range w.Visits {
		v := &w.Visits[i]
		c, ok := resolveCity(v.City)
		if !ok {
			return fmt.Errorf("未找到城市 %s", v.City)
		}
		v.City = c.ID
		if v.ID == "" {
			v.ID = uuid.NewString()
		}
		if v.ID == "return" || len(v.ID) > 64 || strings.Contains(v.ID, "/") || seen[v.ID] || v.Budget < 0 || len(v.Days) > 366 {
			return errors.New("停留城市或预算无效")
		}
		if err := (CityContext{Visit: *v}).validateInputs(); err != nil {
			return err
		}
		seen[v.ID] = true
		if err := checkTime(v.Arrive); err != nil {
			return err
		}
		if err := checkTime(v.Leave); err != nil {
			return err
		}
		dates := map[string]bool{}
		for _, d := range v.Days {
			_, err := time.Parse(time.DateOnly, d.Date)
			if err != nil || dates[d.Date] || len(d.Stops) > 60 {
				return errors.New("请检查每日安排的日期和地点")
			}
			dates[d.Date] = true
			for _, p := range d.Stops {
				if len(p.Address) > 600 || len(p.Notes) > 1800 {
					return errors.New("活动地址或说明过长")
				}
				if p.Name == "" || p.Cost < 0 || p.Cost > 10000000 || math.Abs(p.Lat) > 90 || math.Abs(p.Lng) > 180 {
					return errors.New("地点坐标无效")
				}
			}
		}
	}
	if err := checkTime(w.ReturnAt); err != nil {
		return err
	}
	segments := map[string][2]string{}
	from := w.Origin
	for _, v := range w.Visits {
		segments[v.ID] = [2]string{from, v.City}
		from = v.City
	}
	if w.Return {
		segments["return"] = [2]string{from, w.Origin}
	}
	for id, o := range w.Tickets {
		path, ok := segments[id]
		if !ok || len(o.Legs) == 0 || o.Legs[0].From.City != path[0] || o.Legs[len(o.Legs)-1].To.City != path[1] {
			delete(w.Tickets, id)
		}
	}
	for id, p := range w.Routes {
		if _, ok := segments[id]; !ok {
			delete(w.Routes, id)
			continue
		}
		if len(p.Boundaries) > 0 {
			if len(p.Boundaries) != 2 {
				return errors.New("请选择两个边界城市")
			}
			for _, id := range p.Boundaries {
				if _, ok := findCity(id); !ok {
					return errors.New("请选择有效的边界城市")
				}
			}
			p.Area = nil
			w.Routes[id] = p
		}
		if len(p.ExplicitFields) > 32 {
			return errors.New("交通偏好字段过多")
		}
		for _, stamp := range []string{p.Earliest, p.Latest} {
			if stamp != "" {
				if _, err := time.Parse(wallTimeLayout, stamp); err != nil {
					return errors.New("交通时间无效")
				}
			}
		}
		if p.Latest != "" && p.Earliest > p.Latest {
			return errors.New("最晚抵达不能早于出发")
		}
		mode := ModeDirect
		if p.Transfer {
			mode = ModeTransfer
		}
		if err := (Request{Preferences: p.Preferences, Mode: mode, Via: p.Via}).validatePathShape(); err != nil {
			return err
		}
		if err := p.Preferences.Validate(); err != nil {
			return err
		}
		if p.Date != "" {
			if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
				return errors.New("路段日期无效")
			}
		}
	}
	if len(w.Visits) == 0 {
		w.Visits = nil
	}
	data, _ := json.Marshal(w)
	if len(data) > 128*1024 {
		return errors.New("行程内容过长")
	}
	return nil
}
func resolveCity(value string) (City, bool) {
	for _, c := range cities {
		if c.ID == value || c.Name == value || c.Name+"市" == value {
			return c, true
		}
	}
	return City{}, false
}
func legacyWorkspace(req Request) Workspace {
	hourValue := req.HourValue
	if hourValue == 0 {
		hourValue = 40
	}
	w := Workspace{Title: titleFor(req), Origin: req.Origin, HourValue: hourValue, Routes: map[string]SegmentPrefs{}}
	ids := append(append([]string{}, req.Stopovers...), req.Destination)
	for i, id := range ids {
		if id == "" {
			continue
		}
		key := fmt.Sprintf("visit-%d", i+1)
		w.Visits = append(w.Visits, Visit{ID: key, City: id})
		pref := SegmentPrefs{Preferences: req.Preferences, Via: req.Via, Order: req.Order, Transfer: req.Mode == ModeTransfer, Boundaries: req.Boundaries, Area: req.Area}
		pref.Earliest, pref.Latest, pref.Transport = req.Earliest, req.Latest, req.Transport
		if i < len(req.Dates) {
			pref.Date = req.Dates[i]
		}
		w.Routes[key] = pref
	}
	return w
}

// Keep the legacy route representation readable for clients using the original endpoint.
func (w Workspace) routeRequest() Request {
	req := Request{Origin: w.Origin, Mode: ModeDirect, Order: "value", HourValue: w.HourValue}
	for i, v := range w.Visits {
		pref := w.Routes[v.ID]
		date := pref.Date
		if date == "" {
			stamp := w.DepartAt
			if i > 0 {
				stamp = w.Visits[i-1].Leave
			}
			if len(stamp) >= 10 {
				date = stamp[:10]
			}
		}
		req.Dates = append(req.Dates, date)
		if i == len(w.Visits)-1 {
			req.Destination = v.City
		} else {
			req.Stopovers = append(req.Stopovers, v.City)
		}
		if i == 0 {
			req.Preferences = pref.Preferences
			req.Earliest, req.Latest, req.Transport = pref.Earliest, pref.Latest, pref.Transport
			if pref.Order != "" {
				req.Order = pref.Order
			}
			if pref.Transfer {
				req.Mode = ModeTransfer
				req.Via = pref.Via
				req.Area = pref.Area
				req.Boundaries = pref.Boundaries
			}
		}
	}
	if len(req.Stopovers) > 0 {
		req.PreferredVia = ""
		req.PreferAirRail = false
		req.LegWindows = nil
		req.ExtendedStay = false
		req.Mode = ModeTour
		req.Via = ""
		req.Area = nil
		req.Boundaries = nil
	}
	return req
}

// Older editors replace route fields only. Keep daily plans on retained visits.
func mergeLegacyRoute(w Workspace, req Request) Workspace {
	incoming := legacyWorkspace(req)
	if w.Title == titleFor(w.routeRequest()) {
		w.Title = incoming.Title
	}
	used := map[string]bool{}
	for i, v := range incoming.Visits {
		pref := incoming.Routes[v.ID]
		v.ID = uuid.NewString()
		for _, old := range w.Visits {
			if old.City == v.City && !used[old.ID] {
				v = old
				used[v.ID] = true
				break
			}
		}
		incoming.Visits[i] = v
		if w.Routes == nil {
			w.Routes = map[string]SegmentPrefs{}
		}
		w.Routes[v.ID] = pref
	}
	w.Origin = req.Origin
	if req.HourValue != 0 {
		w.HourValue = req.HourValue
	}
	w.Visits = incoming.Visits
	return w
}

func record(row model.SavedJourney) (Record, error) {
	r := Record{ID: row.ID, Revision: row.Revision}
	if len(row.Workspace) > 0 {
		err := json.Unmarshal(row.Workspace, &r.Workspace)
		return r, err
	}
	var req Request
	if err := json.Unmarshal(row.Payload, &req); err != nil {
		return r, err
	}
	r.Workspace = legacyWorkspace(req)
	return r, nil
}
func (s *Store) Read(ctx context.Context, owner uint, id uuid.UUID) (Record, error) {
	var row model.SavedJourney
	if err := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", owner, id).First(&row).Error; err != nil {
		return Record{}, err
	}
	return record(row)
}

var ErrStale = errors.New("行程已更新，请重新载入并核对")

type LimitError struct{ Wait int }

func (e LimitError) Error() string {
	return fmt.Sprintf("两分钟内已保存五次 Agent 修改，请在 %d 秒后重试。建议已保留。", e.Wait)
}

// Commit serializes confirmations for an account, including across server instances.
func (s *Store) Commit(ctx context.Context, owner uint, id uuid.UUID, revision int64, w Workspace, agentWrite bool) (Record, error) {
	if err := w.Normalize(); err != nil {
		return Record{}, ValidationError{err}
	}
	payload, _ := json.Marshal(w)
	var result Record
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Select("id").Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, owner).Error; err != nil {
			return err
		}
		var row model.SavedJourney
		if id != uuid.Nil {
			if err := tx.Where("id = ? AND user_id = ?", id, owner).First(&row).Error; err != nil {
				return err
			}
			if row.Revision != revision {
				return ErrStale
			}
			old, err := record(row)
			if err != nil {
				return err
			}
			before, _ := json.Marshal(old.Workspace)
			if string(before) == string(payload) {
				result = old
				return nil
			}
		} else {
			row = model.SavedJourney{ID: uuid.New(), UserID: owner, Payload: []byte("{}")}
		}
		var nextAllowed *time.Time
		now := time.Now().UTC()
		if agentWrite {
			var recent []model.JourneyWrite
			if err := tx.Where("user_id = ? AND created_at > ?", owner, now.Add(-2*time.Minute)).Order("created_at desc").Limit(5).Find(&recent).Error; err != nil {
				return err
			}
			if len(recent) == 4 {
				next := recent[3].CreatedAt.Add(2 * time.Minute)
				nextAllowed = &next
			}
			if len(recent) == 5 {
				return LimitError{int(math.Ceil(recent[4].CreatedAt.Add(2 * time.Minute).Sub(now).Seconds()))}
			}
			if err := tx.Where("user_id = ? AND created_at <= ?", owner, now.Add(-2*time.Minute)).Delete(&model.JourneyWrite{}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.JourneyWrite{UserID: owner, CreatedAt: now}).Error; err != nil {
				return err
			}
		}
		row.Payload, _ = json.Marshal(w.routeRequest())
		row.Workspace = payload
		row.Revision++
		if id == uuid.Nil {
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		} else {
			update := tx.Model(&row).Where("revision = ?", revision).Updates(map[string]any{"workspace": row.Workspace, "payload": row.Payload, "revision": row.Revision})
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected != 1 {
				return ErrStale
			}
		}
		result = Record{ID: row.ID, Revision: row.Revision, Workspace: w, NextAgentWriteAt: nextAllowed}
		return nil
	})
	return result, err
}
