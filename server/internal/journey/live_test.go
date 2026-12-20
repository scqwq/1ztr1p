package journey

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type fixtureTool struct{ name, text string }

func fixtureTime(date string) func() time.Time {
	day, err := time.ParseInLocation(time.DateOnly, date, localTime)
	if err != nil {
		panic(err)
	}
	return func() time.Time { return day.AddDate(0, 0, -2) }
}

func (f fixtureTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: f.name}, nil
}
func (f fixtureTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	data, err := json.Marshal(map[string]any{"content": []mcpText{{Text: f.text}}})
	return string(data), err
}

type delayedFixtureTool struct{ fixtureTool }

func (f delayedFixtureTool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	time.Sleep(10 * time.Millisecond)
	return f.fixtureTool.InvokableRun(ctx, args, opts...)
}

func TestMCPProviderReportsCallAndQueueTimeout(t *testing.T) {
	const name = "get-tickets"
	provider := NewMCPProvider([]tool.BaseTool{delayedFixtureTool{fixtureTool{name, "fixture response"}}})
	var started, finished int
	var trace mcpCallTrace
	handler := callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			started++
			if info.Name != "MCP "+name || input.(map[string]string)["tool"] != name {
				t.Fatalf("unexpected trace input: %s %v", info.Name, input)
			}
			return ctx
		}).
		OnEndFn(func(ctx context.Context, _ *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			finished++
			trace = output.(mcpCallTrace)
			return ctx
		}).Build()
	ctx := callbacks.InitCallbacks(t.Context(), &callbacks.RunInfo{Name: "ticket search"}, handler)
	slots := make(chan struct{}, 1)
	ctx = scopedBudget(ctx, 2, slots)
	parts, err := provider.texts(ctx, name, map[string]string{"date": "2027-01-06"})
	if err != nil || len(parts) != 1 || parts[0].Text != "fixture response" {
		t.Fatalf("unexpected MCP result: %v, %v", parts, err)
	}
	if started != 1 || finished != 1 || trace.Tool != name || trace.Status != "ok" || trace.MCPCallMS < 10 {
		t.Fatalf("unexpected MCP trace: started=%d finished=%d %#v", started, finished, trace)
	}

	slots <- struct{}{}
	blocked, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
	defer cancel()
	if _, err := provider.texts(blocked, name, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected queue timeout, got %v", err)
	}
	if started != 2 || finished != 2 || trace.Status != "timeout" || trace.RequestSlotWaitMS <= 0 || trace.GlobalSlotWaitMS != 0 || trace.MCPCallMS != 0 {
		t.Fatalf("unexpected queue timeout trace: started=%d finished=%d %#v", started, finished, trace)
	}
}

func TestLiveSearchKeepsFlightWhenRailIsUnavailable(t *testing.T) {
	day := time.Date(2027, 1, 10, 0, 0, 0, 0, localTime)
	payload := struct {
		Code int
		Data []vfFlight
	}{Code: 200}
	tax, oil := json.Number("50"), json.Number("100")
	flight := vfFlight{Flightno: "TEST1", Depcitycode: "BJS", Arrcitycode: "SHA", Flightdepcode: "PEK", Flightarrcode: "SHA", Flightdeptimeplandate: day.Add(8 * time.Hour).Unix(), Flightarrtimeplandate: day.Add(10 * time.Hour).Unix(), Tax: &tax, Oilfee: &oil}
	if err := json.Unmarshal([]byte(`[{"price":100,"seatnum":0,"classname":"SoldOut"},{"price":400,"seatnum":3,"classname":"Economy"},{"price":1200,"seatnum":1,"classname":"Business"}]`), &flight.Cabins); err != nil {
		t.Fatal(err)
	}
	payload.Data = []vfFlight{flight}
	data, _ := json.Marshal(payload)
	// A malformed row cannot invalidate a separate usable flight. Test numeric and quoted fees.
	var result struct {
		Code int
		Data []json.RawMessage
	}
	data = bytes.Replace(data, []byte(`"Tax":50`), []byte(`"Tax":"50"`), 1)
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	result.Data = append(result.Data, json.RawMessage(`{"Tax":[],"Flightno":"broken"}`))
	data, _ = json.Marshal(result)
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{fixtureTool{"getFlightPriceByCities", "Flight prices: " + string(data)}, fixtureTool{"searchFlights", "{}"}}), LiveConnector{})
	p.now = fixtureTime("2027-01-10")
	req := Request{Mode: ModeDirect, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-01-10"}, Latest: "2027-01-10T10:00", Preferences: Preferences{Seats: []string{"Economy"}}}
	r, err := p.Search(context.Background(), req)
	if err != nil || r.Simulated || len(r.Warnings) != 1 || len(r.Options) != 1 || r.Options[0].FareFen != 55000 {
		t.Fatalf("partial results = %+v, err = %v", r, err)
	}
	if r.AvailableSeats == nil || !slices.Equal(r.AvailableSeats.Flight, []string{"Business", "Economy"}) {
		t.Fatalf("flight inventory = %+v", r.AvailableSeats)
	}
	p.Publish(1, &r)
	page, err := p.Page(1, PageRequest{Snapshot: r.Snapshot, Category: "flight", Page: 1})
	if err != nil || len(page.Options) != 1 {
		t.Fatalf("flight page = %+v, err = %v", page, err)
	}
	w := Workspace{Tickets: map[string]Option{"visit": page.Options[0]}}
	for _, o := range []Option{r.Options[0], page.Options[0], w.Clone().Tickets["visit"]} {
		l := o.Legs[0]
		if l.BaseFareFen == nil || *l.BaseFareFen != 40000 || l.TaxFen == nil || *l.TaxFen != 5000 ||
			l.FuelFeeFen == nil || *l.FuelFeeFen != 10000 || l.FareFen != 55000 || o.FareFen != l.FareFen {
			t.Fatalf("flight price components lost or counted twice: %+v", l)
		}
	}
	req.Latest = "2027-01-10T09:00"
	r, err = p.Search(context.Background(), req)
	if err != nil || len(r.Options) != 0 {
		t.Fatalf("missed arrival cutoff: %+v %v", r, err)
	}
}

func TestFlightZeroFeesAndLegacyQuotes(t *testing.T) {
	day := time.Date(2027, 1, 10, 0, 0, 0, 0, localTime)
	zero := json.Number("0")
	f := vfFlight{Flightno: "MU1", Flightdepcode: "DLC", Flightarrcode: "PVG", Tax: &zero, Oilfee: &zero,
		Flightdeptimeplandate: day.Add(8 * time.Hour).Unix(), Flightarrtimeplandate: day.Add(10 * time.Hour).Unix()}
	if err := json.Unmarshal([]byte(`[{"price":321.25,"seatnum":2,"classname":"经济舱"}]`), &f.Cabins); err != nil {
		t.Fatal(err)
	}
	missing := f
	missing.Flightno = "MU2"
	missing.Oilfee = nil
	payload, _ := json.Marshal(map[string]any{"code": 200, "data": []vfFlight{f, missing}})
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{fixtureTool{"getFlightPriceByCities", string(payload)}}), LiveConnector{})
	r, err := p.Search(t.Context(), Request{Mode: ModeDirect, Transport: Flight, Origin: "dalian", Destination: "shanghai", Dates: []string{"2027-01-10"}})
	if err != nil || len(r.Options) != 1 || r.Options[0].FareFen != 32125 {
		t.Fatal(err, r.Options)
	}
	data, _ := json.Marshal(r.Options[0].Legs[0])
	for _, field := range []string{`"base_fare_fen":32125`, `"tax_fen":0`, `"fuel_fee_fen":0`} {
		if !bytes.Contains(data, []byte(field)) {
			t.Errorf("missing %s in %s", field, data)
		}
	}
	for _, mode := range []Transport{Rail, Flight} {
		data, _ := json.Marshal(Leg{Mode: mode, FareFen: 32125})
		if bytes.Contains(data, []byte("tax_fen")) || bytes.Contains(data, []byte("fuel_fee_fen")) || bytes.Contains(data, []byte("base_fare_fen")) {
			t.Errorf("unexpected itemization: %s", data)
		}
	}
}
func TestHostedFareLiteral(t *testing.T) {
	b, e := fareJSON("Flight prices: {'code': 200, 'data': [None, True, False, \"A'B\"]}")
	if e != nil || !json.Valid(b) {
		t.Fatalf("invalid decoded literal %q: %v", b, e)
	}
}
