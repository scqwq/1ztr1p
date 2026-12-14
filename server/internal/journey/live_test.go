package journey

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type fixtureTool struct{ name, text string }

func (f fixtureTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: f.name}, nil
}
func (f fixtureTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	data, err := json.Marshal(map[string]any{"content": []mcpText{{Text: f.text}}})
	return string(data), err
}
func TestLiveSearchKeepsFlightWhenRailIsUnavailable(t *testing.T) {
	day := time.Date(2027, 1, 10, 0, 0, 0, 0, localTime)
	payload := struct {
		Code int
		Data []vfFlight
	}{Code: 200}
	tax, oil := json.Number("50"), json.Number("100")
	flight := vfFlight{Flightno: "TEST1", Depcitycode: "BJS", Arrcitycode: "SHA", Flightdepcode: "PEK", Flightarrcode: "SHA", Flightdeptimeplandate: day.Add(8 * time.Hour).Unix(), Flightarrtimeplandate: day.Add(10 * time.Hour).Unix(), Tax: &tax, Oilfee: &oil}
	if err := json.Unmarshal([]byte(`[{"price":100,"seatnum":0},{"price":400,"seatnum":3,"classname":"Economy"}]`), &flight.Cabins); err != nil {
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
	req := Request{Mode: ModeDirect, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-01-10"}, Latest: "2027-01-10T10:00"}
	r, err := p.Search(context.Background(), req)
	if err != nil || r.Simulated || len(r.Warnings) != 1 || len(r.Options) != 1 || r.Options[0].FareFen != 55000 {
		t.Fatalf("partial results = %+v, err = %v", r, err)
	}
	req.Latest = "2027-01-10T09:00"
	r, err = p.Search(context.Background(), req)
	if err != nil || len(r.Options) != 0 {
		t.Fatalf("missed arrival cutoff: %+v %v", r, err)
	}
}
func TestHostedFareLiteral(t *testing.T) {
	b, e := fareJSON("Flight prices: {'code': 200, 'data': [None, True, False, \"A'B\"]}")
	if e != nil || !json.Valid(b) {
		t.Fatalf("invalid decoded literal %q: %v", b, e)
	}
}
