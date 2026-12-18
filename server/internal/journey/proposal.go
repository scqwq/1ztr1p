package journey

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Proposal struct {
	Token  uuid.UUID `json:"token"`
	Before Record    `json:"before"`
	After  Workspace `json:"after"`
}
type pendingKey struct {
	Owner uint
	ID    uuid.UUID
}
type pendingEntry struct {
	Proposal
	expires time.Time
	saved   *Record
}
type Proposals struct {
	// Independent buckets avoid holding a global lock during a confirmation.
	buckets [64]proposalBucket
}
type proposalBucket struct {
	sync.Mutex
	entries map[pendingKey]pendingEntry
}

func (p *Proposals) bucket(k pendingKey) *proposalBucket { return &p.buckets[k.Owner%64] }
func (b *proposalBucket) clean(now time.Time) {
	if b.entries == nil {
		b.entries = make(map[pendingKey]pendingEntry)
	}
	for k, e := range b.entries {
		if !e.expires.After(now) {
			delete(b.entries, k)
		}
	}
}
func (p *Proposals) Get(owner uint, id uuid.UUID) *Proposal {
	k := pendingKey{owner, id}
	b := p.bucket(k)
	b.Lock()
	defer b.Unlock()
	b.clean(time.Now())
	e, ok := b.entries[k]
	if !ok || e.saved != nil {
		return nil
	}
	return &e.Proposal
}
func (p *Proposals) Stage(owner uint, base Record, previous uuid.UUID, w Workspace) (*Proposal, error) {
	if err := w.Normalize(); err != nil {
		return nil, ValidationError{err}
	}
	k := pendingKey{owner, base.ID}
	b := p.bucket(k)
	b.Lock()
	defer b.Unlock()
	b.clean(time.Now())
	current := b.entries[k]
	active := uuid.Nil
	if current.saved == nil && current.Before.Revision == base.Revision {
		active = current.Token
	}
	if active != previous {
		return nil, ErrStale
	}
	if len(b.entries) >= 1024 && current.Token == uuid.Nil {
		return nil, errors.New("待确认的行程过多，请稍后重试")
	}
	next := Proposal{Token: uuid.New(), Before: base, After: w}
	b.entries[k] = pendingEntry{Proposal: next, expires: time.Now().Add(time.Hour)}
	return &next, nil
}
func (p *Proposals) Confirm(ctx context.Context, store *Store, owner uint, id, token uuid.UUID) (Record, error) {
	k := pendingKey{owner, id}
	b := p.bucket(k)
	b.Lock()
	defer b.Unlock()
	b.clean(time.Now())
	e, ok := b.entries[k]
	if !ok || token == uuid.Nil || e.Token != token {
		return Record{}, ErrStale
	}
	if e.saved != nil {
		return *e.saved, nil
	}
	r, err := store.Commit(ctx, owner, id, e.Before.Revision, e.After, true)
	if err == nil {
		e.saved = &r
		b.entries[k] = e
	}
	return r, err
}
func (p *Proposals) Cancel(owner uint, id, token uuid.UUID) error {
	k := pendingKey{owner, id}
	b := p.bucket(k)
	b.Lock()
	defer b.Unlock()
	if e, ok := b.entries[k]; ok && e.Token == token {
		delete(b.entries, k)
		return nil
	}
	return ErrStale
}

// Scoped run state is only supplied by the authenticated Web itinerary handler.
type TransferChoice struct {
	Index int    `json:"index" jsonschema_description:"One-based index of the destination visit after this connection"`
	City  string `json:"city" jsonschema_description:"Required transfer city name or catalog ID"`
}
type DraftTurn struct {
	Transfers []TransferChoice
	sync.Mutex
	Next       *Workspace
	Base       *Workspace
	City       *CityContext
	CityLocked []string
	Visit      *Visit
}
type draftKey struct{}

func WithDraftTurn(ctx context.Context, t *DraftTurn) context.Context {
	return context.WithValue(ctx, draftKey{}, t)
}
func DraftFrom(ctx context.Context) *DraftTurn { t, _ := ctx.Value(draftKey{}).(*DraftTurn); return t }
