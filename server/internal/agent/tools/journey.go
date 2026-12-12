package tools

import (
	"context"
	"errors"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type itineraryDraft struct {
	Transfers []journey.TransferChoice `json:"transfer_cities,omitempty"`
	Title     string                   `json:"title"`
	Origin    string                   `json:"origin,omitempty" jsonschema_description:"Chinese city name or catalog ID"`
	DepartAt  string                   `json:"depart_at,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	Return    bool                     `json:"return"`
	ReturnBy  string                   `json:"return_by,omitempty" jsonschema_description:"depart for earliest return departure; arrive for latest home arrival"`
	ReturnAt  string                   `json:"return_at,omitempty" jsonschema_description:"YYYY-MM-DDTHH:MM in Beijing time"`
	HourValue int                      `json:"hour_value" jsonschema_description:"CNY paid to save one hour"`
	Visits    []journey.Visit          `json:"visits" jsonschema_description:"Ordered stops; retain existing visit IDs. New stops can omit id. Include all unchanged visits."`
}

func NewJourneyProposalTool() (tool.InvokableTool, error) {
	return utils.InferTool("propose_journey", "Preview a new or revised itinerary for the active workspace only. Use ordered visits for sightseeing or overnight stays, and separate transfer cities for connections. Supply the complete desired plan. This never saves or confirms changes.", func(ctx context.Context, d itineraryDraft) (string, error) {
		turn := journey.DraftFrom(ctx)
		if turn == nil || turn.City != nil {
			return "", errors.New("请先在对话中选择新行程或载入行程")
		}
		w := journey.Workspace{Title: d.Title, Origin: d.Origin, DepartAt: d.DepartAt, Return: d.Return, ReturnAt: d.ReturnAt, ReturnBy: d.ReturnBy, HourValue: d.HourValue, Visits: d.Visits}
		if err := w.Normalize(); err != nil {
			return "", err
		}
		turn.Lock()
		turn.Next = &w
		turn.Transfers = d.Transfers
		turn.Unlock()
		return "预览已准备，请用户查看差异后点击确认。", nil
	})
}
