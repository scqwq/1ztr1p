package journey

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	pageSize          = 10
	snapshotTTL       = 5 * time.Minute
	maxSnapshots      = 96
	maxOwnerSnapshots = 16
)

func (o Option) Category() string {
	if o.Kind == "tour" {
		return "tour"
	}
	mode := o.Legs[0].Mode
	if len(o.Legs) == 1 {
		return string(mode)
	}
	for _, l := range o.Legs[1:] {
		if l.Mode != mode {
			return "air_rail"
		}
	}
	return string(mode) + "_transfer"
}

type PageRequest struct {
	Snapshot string `json:"snapshot" binding:"required"`
	Category string `json:"category" enums:"rail,flight,rail_transfer,flight_transfer,air_rail" binding:"required"`
	Page     int    `json:"page" binding:"min=1"`
}
type Page struct {
	Category string   `json:"category"`
	Page     int      `json:"page"`
	Total    int      `json:"total"`
	Options  []Option `json:"options"`
}
type snapshot struct {
	owner   uint
	expires time.Time
	groups  map[string][]Option
}
type snapshots struct {
	mu      sync.Mutex
	entries map[string]snapshot
}

// Publish moves the complete ranked groups into an immutable, owner-bound
// snapshot. Only a short legacy preview is serialized with the recommendation.
func (p *Planner) Publish(owner uint, r *Result) {
	if owner == 0 || len(r.Direct)+len(r.Transfers) == 0 {
		return
	}
	groups := map[string][]Option{}
	r.Counts = map[string]int{}
	for _, list := range [][]Option{r.Direct, r.Transfers} {
		for _, o := range list {
			k := o.Category()
			groups[k] = append(groups[k], o)
			r.Counts[k]++
		}
	}
	r.Direct = legacyPreview(r.Direct)
	r.Transfers = legacyPreview(r.Transfers)
	r.Snapshot = uuid.NewString()
	expires := r.QueriedAt.Add(snapshotTTL)
	r.ExpiresAt = &expires
	c := &p.pages
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]snapshot{}
	}
	now := time.Now()
	var oldest, own string
	n := 0
	for k, v := range c.entries {
		if !v.expires.After(now) {
			delete(c.entries, k)
			continue
		}
		if oldest == "" || v.expires.Before(c.entries[oldest].expires) {
			oldest = k
		}
		if v.owner == owner {
			n++
			if own == "" || v.expires.Before(c.entries[own].expires) {
				own = k
			}
		}
	}
	if n >= maxOwnerSnapshots {
		delete(c.entries, own)
	} else if len(c.entries) >= maxSnapshots {
		delete(c.entries, oldest)
	}
	c.entries[r.Snapshot] = snapshot{owner, expires, groups}
}

func legacyPreview(list []Option) []Option {
	if len(list) <= pageSize {
		return list
	}
	counts := map[string]int{}
	preview := make([]Option, 0, 2*pageSize)
	for _, o := range list {
		key := o.Category()
		if counts[key] < pageSize {
			preview = append(preview, o)
			counts[key]++
		}
	}
	return preview
}

func (p *Planner) Page(owner uint, req PageRequest) (Page, error) {
	c := &p.pages
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.entries[req.Snapshot]
	if !ok || s.owner != owner || !time.Now().Before(s.expires) {
		return Page{}, errors.New("报价已失效，请重新查询")
	}
	list := s.groups[req.Category]
	if req.Page < 1 || req.Page > (len(list)+pageSize-1)/pageSize {
		return Page{}, errors.New("无效的方案分类或页码")
	}
	start := (req.Page - 1) * pageSize
	return Page{req.Category, req.Page, len(list), list[start:min(len(list), start+pageSize)]}, nil
}
