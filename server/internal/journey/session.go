package journey

import (
	"context"
	"errors"
	"sync"
	"time"
)

// TicketSession is request-local. Only server-sourced offers can be confirmed as live.
type TicketSession struct {
	mu        sync.Mutex
	Planner   *Planner
	Bound     *Request
	Policy    *RoutePolicy
	planError error
	Result    *Result
	Confirmed map[string]CheckedOffer
	searches  int
	planned   bool
}
type CheckedOffer struct {
	Option  Option
	Request Request
}
type ticketKey struct{}

func WithTickets(ctx context.Context, s *TicketSession) context.Context {
	return context.WithValue(withCallBudget(ctx), ticketKey{}, s)
}
func Tickets(ctx context.Context) *TicketSession {
	s, _ := ctx.Value(ticketKey{}).(*TicketSession)
	return s
}

// Search is used by Function Calling. A specialist must finish parsing
// the extra constraints before starting a live search.
func (s *TicketSession) Search(ctx context.Context, req Request) (Result, error) {
	return s.search(ctx, req, false)
}
func (s *TicketSession) Finish(ctx context.Context) (Result, bool, error) {
	result, err := s.search(ctx, Request{}, true)
	return result, s.planned, err
}
func (s *TicketSession) search(ctx context.Context, req Request, fallback bool) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Bound != nil {
		if fallback && !s.planned && s.planError == nil && s.Policy != nil && s.Policy.stay != nil {
			merged, err := s.Policy.merge(*s.Bound, Request{}, nil)
			if err != nil {
				return Result{}, ValidationError{err}
			}
			*s.Bound = merged
		}
		if s.planError != nil {
			return Result{}, ValidationError{s.planError}
		}
		if !fallback && !s.planned {
			return Result{}, errors.New("请先调用 write_plan 确认本段附加约束")
		}
		if s.Result != nil {
			return *s.Result, nil
		}
		req = *s.Bound
	} else if s.searches >= 3 {
		return Result{}, errors.New("本轮查票次数已达上限")
	}
	s.searches++
	ctx, cancel := context.WithTimeout(ctx, SearchTimeout)
	defer cancel()
	result, err := s.Planner.Search(ctx, req)
	if err != nil {
		return Result{}, err
	}
	result.Applied = &req
	if s.Bound != nil {
		s.Result = &result
	}
	return result, nil
}
func (s *TicketSession) Date() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Bound == nil || len(s.Bound.Dates) == 0 {
		return ""
	}
	return s.Bound.Dates[0]
}
func (s *TicketSession) Remember(id string, o Option, r Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Confirmed == nil {
		s.Confirmed = map[string]CheckedOffer{}
	}
	s.Confirmed[id] = CheckedOffer{o, r}
}
func (s *TicketSession) Lookup(id string) (CheckedOffer, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.Confirmed[id]
	return o, ok
}
func CityByName(value string) (City, bool) { return resolveCity(value) }
func Clock() *time.Location                { return localTime }

// Refine applies the active route policy. Older sessions only tighten limits.
func (s *TicketSession) Refine(extra Request, clear ...string) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Bound == nil {
		return Request{}, errors.New("未选择交通段")
	}
	if s.Result != nil {
		return *s.Bound, errors.New("当前查询已完成")
	}
	if s.Policy != nil {
		r, err := s.Policy.merge(*s.Bound, extra, clear)
		if s.Planner != nil && s.Planner.logger != nil {
			s.Planner.logger.Info("journey_refinement", "suggested", constraintSummary(extra), "normalized_stay", s.Policy.stay != nil, "invalid", err != nil, "locked_count", len(s.Policy.Locked))
		}
		s.planError = err
		if err != nil {
			return *s.Bound, err
		}
		s.planned = true
		*s.Bound = r
		return r, nil
	}
	r := *s.Bound
	if extra.Earliest > r.Earliest {
		r.Earliest = extra.Earliest
	}
	if extra.Latest != "" && (r.Latest == "" || extra.Latest < r.Latest) {
		r.Latest = extra.Latest
	}
	if extra.BudgetFen > 0 && (r.BudgetFen == 0 || r.BudgetFen > extra.BudgetFen) {
		r.BudgetFen = extra.BudgetFen
	}
	if extra.MinWait > r.MinWait {
		r.MinWait = extra.MinWait
	}
	if extra.MaxWait > 0 && extra.MaxWait < r.waitLimit() {
		r.MaxWait = extra.MaxWait
	}
	if extra.MaxTransfers > 0 && extra.MaxTransfers < r.transferLimit() {
		r.MaxTransfers = extra.MaxTransfers
	}
	if extra.Mode == ModeDirect && r.Mode == ModeTransfer {
		if r.Via != "" || len(r.Area)+len(r.Boundaries) > 0 {
			return r, errors.New("只查直达与指定中转条件冲突")
		}
		r.Mode = ModeDirect
	}
	if extra.Via != "" {
		via, ok := findCity(extra.Via)
		if !ok || r.Mode != ModeTransfer || r.Via != "" && r.Via != via.ID {
			return r, errors.New("中转要求与表单冲突")
		}
		r.Via = via.ID
	}
	if extra.Transport != "" {
		if r.Transport != "" && r.Transport != extra.Transport {
			return r, errors.New("交通方式冲突")
		}
		r.Transport = extra.Transport
	}
	if len(extra.Seats) > 0 {
		var seats []string
		for _, seat := range extra.Seats {
			if seatAllowed(r.Seats, seat) {
				seats = append(seats, seat)
			}
		}
		if len(seats) == 0 {
			return r, errors.New("席别要求冲突")
		}
		r.Seats = seats
	}
	r.Luggage = r.Luggage || extra.Luggage
	r.PreferDirect = r.PreferDirect || extra.PreferDirect
	r.AvoidEarly = r.AvoidEarly || extra.AvoidEarly
	if extra.Order != "" {
		r.Order = extra.Order
	}
	if _, err := validate(r, false); err != nil {
		return r, err
	}
	s.planned = true
	*s.Bound = r
	return r, nil
}
