package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/gin-gonic/gin"
)

type pageSource struct{ calls int }

func (*pageSource) Simulated() bool { return true }
func (p *pageSource) Search(_ context.Context, q journey.QuoteQuery) ([]journey.Leg, error) {
	p.calls++
	var legs []journey.Leg
	for i := range 15 {
		legs = append(legs, journey.Leg{ID: fmt.Sprintf("G%d", i), Mode: journey.Rail, Departs: q.Date.Add(time.Hour), Arrives: q.Date.Add(2 * time.Hour), From: journey.Terminal{ID: "A", City: q.Origin.ID}, To: journey.Terminal{ID: "B", City: q.Destination.ID}, FareFen: 100 + i})
	}
	return legs, nil
}
func TestJourneySearchAndPageWithoutAgent(t *testing.T) {
	provider := &pageSource{}
	h := NewJourneyHandler(journey.NewPlanner(provider, journey.LiveConnector{}), nil)
	post := func(fn gin.HandlerFunc, user, body string, status int) []byte {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		if user != "" {
			c.Set(middleware.ContextUserIDKey, user)
		}
		fn(c)
		if rec.Code != status {
			t.Fatalf("unexpected HTTP %d: %s", rec.Code, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	req := `{"mode":"direct","origin":"beijing","destination":"shanghai","dates":["2027-02-01"]}`
	post(h.Search, "", req, 401)
	var first struct{ Data journey.Result }
	if err := json.Unmarshal(post(h.Search, "7", req, 200), &first); err != nil || first.Data.Counts["rail"] != 15 || len(first.Data.Options) != 10 {
		t.Fatal(err, first.Data.Counts)
	}
	body := fmt.Sprintf(`{"snapshot":%q,"category":"rail","page":2}`, first.Data.Snapshot)
	post(h.Page, "", body, 401)
	post(h.Page, "8", body, 400)
	var next struct{ Data journey.Page }
	if err := json.Unmarshal(post(h.Page, "7", body, 200), &next); err != nil || len(next.Data.Options) != 5 || next.Data.Options[0].Legs[0].ID != "G10" || provider.calls != 1 {
		t.Fatal(err, next.Data, provider.calls)
	}
}
