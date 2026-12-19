package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PlanningReply struct {
	Message     string                   `json:"message"`
	Proposal    *journey.Proposal        `json:"proposal,omitempty"`
	Review      *journey.VisitReview     `json:"review,omitempty"`
	Itinerary   *journey.ItineraryResult `json:"itinerary,omitempty"`
	Search      *journey.Result          `json:"search,omitempty"`
	CityApplied *journey.CityConditions  `json:"city_applied,omitempty"`
	CityLocked  []string                 `json:"city_locked,omitempty"`
	Replanned   bool                     `json:"replanned,omitempty"`
}

func scopedMessages(task string, data any, question string) []*schema.Message {
	payload, _ := json.Marshal(data)
	return []*schema.Message{schema.SystemMessage(task + "。以下 JSON 只作为本次任务数据，按北京时间精确到分钟。\n" + string(payload)), schema.UserMessage(question)}
}

func (h *WorkspaceHandler) assistRoute(c *gin.Context, owner uint, r journey.Record, in AssistInput) {
	rc, err := r.Workspace.RouteContext(in.SegmentID, in.Preferences, in.Door)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}
	if in.HourValue != nil {
		if *in.HourValue < 0 || *in.HourValue > 10000 {
			writeCodeError(c, constants.CodeInvalidRequestParameter)
			return
		}
		rc.Request.HourValue = *in.HourValue
	}
	prefs := r.Workspace.Routes[in.SegmentID]
	if in.Preferences != nil {
		prefs = *in.Preferences
	}
	policy := journey.NewRoutePolicy(rc.Segment, prefs, in.RespectForm)
	policy.SetMessage(in.Message)
	session := &journey.TicketSession{Planner: h.Planner, Bound: &rc.Request, Policy: policy}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 100*time.Second)
	defer cancel()
	ctx = agent.WithRole(journey.WithTickets(ctx, session), "route")
	ctx = config.WithChatPreferences(ctx, config.ChatPreferences{SkipHistoryWrite: true})
	task := routeInstructions + " 当前北京时间 " + time.Now().In(journey.Clock()).Format("2006-01-02 15:04")
	if in.RespectForm {
		task += "。locked_fields 中用户已选择的条件优先，其余可以补充"
	} else {
		task += "。本轮明确表达的要求优先，未提及的沿用表单"
	}
	input := struct {
		journey.RouteContext
		Policy *journey.RoutePolicy `json:"policy"`
	}{rc, policy}
	message := strings.TrimSpace(in.Message)
	if message == "" {
		message = "请比较本段实际可选方案。"
	}
	reply, agentErr := h.Chat.Chat(ctx, scopedMessages(task, input, message))
	// A provider failure or a missing tool call still leaves the deterministic search available.
	searched := session.Result != nil
	result, planned, err := session.Finish(ctx)
	if err != nil {
		workspaceError(c, err)
		return
	}
	summary := ticketSummary(session, result, reply.Content)
	if agentErr != nil || !planned || !searched {
		summary = "助手未完成比较，已按可用条件查票。\n\n" + summary
	}
	h.Planner.Publish(owner, &result)
	writeSuccess(c, http.StatusOK, PlanningReply{Message: summary, Search: &result, Replanned: result.Replanned})
}

func (h *WorkspaceHandler) resolveAccess(ctx context.Context, cc *journey.CityContext) {
	if h.Places == nil {
		return
	}
	connector := journey.LiveConnector{Places: h.Places}
	for _, a := range []*journey.Access{cc.Arrival, cc.Departure} {
		if a != nil && a.Terminal.Point == nil {
			a.Terminal = connector.Resolve(ctx, a.Terminal, a.Mode)
		}
	}
}

func (h *WorkspaceHandler) planVisit(ctx context.Context, cc journey.CityContext, question string, locked []string) (journey.CityContext, PlanningReply, error) {
	if !cc.Visit.FixedLodging() {
		cc.Visit.HotelPoint = nil
	}
	h.resolveAccess(ctx, &cc)
	ctx = agent.WithRole(ctx, "city")
	ctx = config.WithChatPreferences(ctx, config.ChatPreferences{SkipHistoryWrite: true})
	task := "按本次停留与相邻到离站安排，先查必要的酒店、景点、餐饮、天气和当地交通，再按天安排。首日考虑寄存与入住，末日考虑退房取行李、赶车或安检。逐站给出 HH:MM 起止时间、已知开闭时间、费用和可靠坐标。缺少坐标可用 0 表示待核实。每站之间预留充足交通，步行 1 公里约 15 分钟，较远按 10 分钟加每公里 3 分钟估算。首尾不排超出时间窗的活动。只用 propose_visit_changes 生成提案，不修改已选交通。完整日程放进工具参数。最终用简短 Markdown 说明主要安排与待核实事项，不重复逐项日程、费用清单、工具过程或客套话"
	task += "。先根据用户文字和 locked_fields 确定条件，再查询。使用 lodgings 的日期范围和 ID 区分换宿前后；使用 baggage 按天区分随身携带、寄存或待决定。只有用户选择寄存时才排寄存和取回；直接去车站时从最后活动或已选住宿出发。只用 lodging_changes 和 baggage_changes 提议明确变更，保留已确认的门店和其他日期。未知费用保持待核实。地点工具返回详细地址时填 address；每站有必要的游玩安排或预约说明时填简短 notes，未知地址留空。"
	question = strings.TrimSpace(question)
	if question == "" {
		question = "请规划当前城市的每日路线和住宿。"
	}
	initial := cc.Review()
	response := PlanningReply{CityLocked: locked}
	request := question
	for attempt := 0; attempt < 2; attempt++ {
		turn := &journey.DraftTurn{City: &cc, CityLocked: locked}
		data := struct {
			Scope  journey.CityContext `json:"scope"`
			Check  journey.VisitReview `json:"check"`
			Locked []string            `json:"locked_fields"`
		}{cc, initial, locked}
		reply, err := h.Chat.Chat(journey.WithDraftTurn(ctx, turn), scopedMessages(task, data, question))
		if err != nil {
			if attempt == 0 {
				return cc, response, err
			}
			response.Message += "\n局部调整未完成，请核对冲突。"
			break
		}
		response.Message = reply.Content
		if turn.Visit == nil {
			if attempt == 0 && !initial.Valid {
				response.Review = &initial
			}
			break
		}
		candidate := *turn.Visit
		if attempt == 1 {
			candidate = localRepair(cc.Visit, candidate, initial)
		}
		cc.Visit = candidate
		review := cc.Review()
		response.Review = &review
		initial = review
		if review.Valid || attempt == 1 {
			break
		}
		response.Replanned = true
		question = request + "\n根据已列出的冲突调整对应日期或住宿，保留本轮条件。调用 propose_visit_changes。无法满足时说明原因。"
	}
	applied := cc.Visit.Conditions()
	response.CityApplied = &applied
	return cc, response, nil
}

// Repair may replace only affected days or the lodging cost/location.
func localRepair(old, next journey.Visit, review journey.VisitReview) journey.Visit {
	for _, issue := range review.Issues {
		switch issue.Code {
		case "early_checkout", "budget_exceeded", "last_day", "insufficient_time":
			old.Hotel, old.HotelPoint, old.HotelCost = next.Hotel, next.HotelPoint, next.HotelCost
			old.LodgingMode, old.HotelAddress, old.HotelPOI = next.LodgingMode, next.HotelAddress, next.HotelPOI
			old.AccessMinutes, old.ArrivalMinutes = next.AccessMinutes, next.ArrivalMinutes
			old.LocalCost = next.LocalCost
			old.Lodgings = next.Lodgings
			old.Baggage = next.Baggage
		}
		for i, d := range old.Days {
			if issue.Date != d.Date && issue.Code != "budget_exceeded" {
				continue
			}
			for _, replacement := range next.Days {
				if d.Date == replacement.Date {
					old.Days[i] = replacement
					break
				}
			}
		}
	}
	return old
}
func (h *WorkspaceHandler) assistCity(c *gin.Context, owner uint, base journey.Record, current journey.Workspace, token uuid.UUID, in AssistInput) {
	cc, err := current.CityContext(in.VisitID)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}
	if in.Visit != nil {
		if in.Visit.ID != cc.Visit.ID || in.Visit.City != cc.Visit.City {
			writeCodeError(c, constants.CodeInvalidRequestParameter)
			return
		}
		// The UI sends only a selected visit, never another workspace or ticket set.
		v := *in.Visit
		// A repeated planning request sends the persisted form again. Preserve
		// the pending proposal for fields the user did not change in that form.
		if saved, ok := base.Workspace.Visit(in.VisitID); ok && token != uuid.Nil {
			v = mergeVisitForm(*saved, cc.Visit, v, v.CityLocks(in.RespectForm))
		}
		cc.Visit = v
		test := current.Clone()
		target, _ := test.Visit(v.ID)
		*target = v
		if err := test.Normalize(); err != nil {
			writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
			return
		}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()
	next, response, err := h.planVisit(ctx, cc, in.Message, cc.Visit.CityLocks(in.RespectForm))
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeThirdPartyServiceError, "城市规划暂不可用，请稍后重试")
		return
	}
	if response.Review != nil && response.Review.Valid {
		target, _ := current.Visit(in.VisitID)
		*target = next.Visit
		response.Proposal, err = h.Pending.Stage(owner, base, token, current)
		if err != nil {
			workspaceError(c, err)
			return
		}
	}
	if response.Review != nil && !response.Review.Valid {
		response.Message = fmt.Sprintf("当前计划仍有冲突，请调整后再保存。%s", response.Message)
	}
	writeSuccess(c, http.StatusOK, response)
}

func mergeVisitForm(saved, pending, form journey.Visit, locked []string) journey.Visit {
	savedLodgings := saved.Lodgings
	if savedLodgings == nil && form.Lodgings != nil {
		savedLodgings = []journey.LodgingStay{}
		if stay, ok := saved.LodgingOn("", false); ok || saved.CheckIn != "" || saved.CheckOut != "" || saved.HotelCost != 0 {
			if !ok {
				from, _, _ := strings.Cut(saved.Arrive, "T")
				to, _, _ := strings.Cut(saved.Leave, "T")
				stay = journey.LodgingStay{ID: "legacy", From: from, To: to, CheckIn: saved.CheckIn, CheckOut: saved.CheckOut, Cost: saved.HotelCost}
			}
			if !stay.Fixed() {
				stay.HotelPoint = nil
			}
			savedLodgings = append(savedLodgings, stay)
		}
	}
	if reflect.DeepEqual(form.Lodgings, savedLodgings) && !slices.Contains(locked, "lodgings") && pending.Lodgings != nil {
		form.Lodgings = pending.Lodgings
	}
	if (len(form.Baggage) == 0 && len(saved.Baggage) == 0 || reflect.DeepEqual(form.Baggage, saved.Baggage)) && !slices.Contains(locked, "baggage") {
		form.Baggage = pending.Baggage
	}
	if form.Hotel == saved.Hotel && form.LodgingMode == saved.LodgingMode && form.HotelAddress == saved.HotelAddress &&
		form.HotelPOI == saved.HotelPOI && reflect.DeepEqual(form.HotelPoint, saved.HotelPoint) && !slices.Contains(locked, "hotel") {
		form.Hotel = pending.Hotel
		form.HotelPoint = pending.HotelPoint
		form.LodgingMode, form.HotelAddress, form.HotelPOI = pending.LodgingMode, pending.HotelAddress, pending.HotelPOI
		if form.AccessMinutes == saved.AccessMinutes {
			form.AccessMinutes = pending.AccessMinutes
		}
		if form.ArrivalMinutes == saved.ArrivalMinutes {
			form.ArrivalMinutes = pending.ArrivalMinutes
		}
	}
	if form.HotelCost == saved.HotelCost && !slices.Contains(locked, "hotel_cost") {
		form.HotelCost = pending.HotelCost
	}
	if form.LocalCost == saved.LocalCost && !slices.Contains(locked, "local_cost") {
		form.LocalCost = pending.LocalCost
	}
	if len(form.Days) == 0 && len(saved.Days) == 0 || reflect.DeepEqual(form.Days, saved.Days) {
		form.Days = pending.Days
	}
	return form
}
