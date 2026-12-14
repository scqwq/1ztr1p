package journey

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

type countedPairs struct {
	DemoProvider
	calls atomic.Int32
}

func (p *countedPairs) Search(ctx context.Context, q QuoteQuery) ([]Leg, error) {
	p.calls.Add(1)
	time.Sleep(time.Millisecond)
	return p.DemoProvider.Search(ctx, q)
}
func BenchmarkTransferPipeline(b *testing.B) {
	p := &countedPairs{}
	planner := NewPlanner(p, DemoConnector{})
	var r Result
	for b.Loop() {
		var err error
		r, err = planner.Search(b.Context(), Request{Mode: ModeTransfer, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-01-10"}})
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(p.calls.Load())/float64(b.N), "pairs/op")
	b.ReportMetric(float64(len(r.Direct)+len(r.Transfers)), "returned/op")
}
