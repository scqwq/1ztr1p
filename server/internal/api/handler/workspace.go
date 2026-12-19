package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkspaceHandler struct {
	Planner *journey.Planner
	Places  *mapsearch.Service
	Store   *journey.Store
	Chat    agent.ChatService
	Pending journey.Proposals
}
type WorkspaceInput struct {
	Revision  int64             `json:"revision"`
	Workspace journey.Workspace `json:"workspace"`
	CitySave  *CitySaveOptions  `json:"city_save,omitempty"`
}
type CitySaveOptions struct {
	VisitID        string `json:"visit_id"`
	AllowConflicts bool   `json:"allow_conflicts,omitempty"`
}
type AssistInput struct {
	RespectForm bool                  `json:"respect_form,omitempty"`
	SegmentID   string                `json:"segment_id,omitempty"`
	Preferences *journey.SegmentPrefs `json:"preferences,omitempty"`
	HourValue   *int                  `json:"hour_value,omitempty"`
	Door        bool                  `json:"door,omitempty"`
	Revision    *int64                `json:"revision,omitempty"`
	Visit       *journey.Visit        `json:"visit,omitempty"`
	Message     string                `json:"message"`
	Mode        string                `json:"mode" enums:"chat,city,route,all"`
	VisitID     string                `json:"visit_id,omitempty"`
	History     []TurnMessage         `json:"history,omitempty"`
}
type TurnMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type ConfirmInput struct {
	Token uuid.UUID `json:"token"`
}

func workspaceKey(c *gin.Context) (uint, uuid.UUID, bool) {
	owner, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return 0, uuid.Nil, false
	}
	if c.Param("id") == "new" {
		return owner, uuid.Nil, true
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil || id == uuid.Nil {
		writeCodeError(c, constants.CodeInvalidUUID)
		return 0, uuid.Nil, false
	}
	return owner, id, true
}
func workspaceError(c *gin.Context, err error) {
	var invalid journey.ValidationError
	var limit journey.LimitError
	switch {
	case errors.As(err, &invalid):
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, invalid.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeCodeError(c, constants.CodeResourceNotFound)
	case errors.As(err, &limit):
		c.Header("Retry-After", strconv.Itoa(limit.Wait))
		writeCodeErrorMessage(c, constants.CodeTooManyRequests, limit.Error())
	case errors.Is(err, journey.ErrStale):
		writeCodeErrorMessage(c, constants.CodeAgentBusy, err.Error())
	default:
		writeCodeError(c, constants.CodeInternalServerError)
	}
}
func bindWorkspace(c *gin.Context, body any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	if err := c.ShouldBindJSON(body); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return false
	}
	return true
}
func (h *WorkspaceHandler) base(c *gin.Context, owner uint, id uuid.UUID) (journey.Record, bool) {
	if id == uuid.Nil {
		return journey.Record{Workspace: journey.Workspace{HourValue: 40}}, true
	}
	r, err := h.Store.Read(c.Request.Context(), owner, id)
	if err != nil {
		workspaceError(c, err)
		return r, false
	}
	return r, true
}
func (h *WorkspaceHandler) Read(c *gin.Context) {
	owner, id, ok := workspaceKey(c)
	if !ok {
		return
	}
	r, ok := h.base(c, owner, id)
	if !ok {
		return
	}
	p := h.Pending.Get(owner, id)
	if p != nil && p.Before.Revision != r.Revision {
		p = nil
	}
	writeSuccess(c, 200, gin.H{"record": r, "proposal": p})
}
func (h *WorkspaceHandler) Save(c *gin.Context) {
	owner, id, ok := workspaceKey(c)
	if !ok {
		return
	}
	var in WorkspaceInput
	if !bindWorkspace(c, &in) {
		return
	}
	if in.CitySave != nil && !h.reviewCitySave(c, owner, id, &in) {
		return
	}
	r, err := h.Store.Commit(c.Request.Context(), owner, id, in.Revision, in.Workspace, false)
	if err != nil {
		workspaceError(c, err)
		return
	}
	writeSuccess(c, 200, r)
}

func (h *WorkspaceHandler) reviewCitySave(c *gin.Context, owner uint, id uuid.UUID, in *WorkspaceInput) bool {
	base, ok := h.base(c, owner, id)
	if !ok {
		return false
	}
	if base.Revision != in.Revision {
		workspaceError(c, journey.ErrStale)
		return false
	}
	if err := in.Workspace.Normalize(); err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return false
	}
	cc, err := in.Workspace.CityContext(in.CitySave.VisitID)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return false
	}
	if in.CitySave.AllowConflicts {
		return true
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	h.prepareCityReview(ctx, &cc)
	if report := cc.Review(); !report.Valid {
		c.JSON(http.StatusUnprocessableEntity, apiresponse.Body{
			ErrCode: constants.CodeInvalidRequestParameter, ErrMsg: "安排有时间或预算冲突", Data: report,
		})
		return false
	}
	return true
}
func (h *WorkspaceHandler) Confirm(c *gin.Context) {
	owner, id, ok := workspaceKey(c)
	if !ok {
		return
	}
	var in ConfirmInput
	if !bindWorkspace(c, &in) {
		return
	}
	r, err := h.Pending.Confirm(c.Request.Context(), h.Store, owner, id, in.Token)
	if err != nil {
		workspaceError(c, err)
		return
	}
	writeSuccess(c, 200, r)
}
func (h *WorkspaceHandler) Cancel(c *gin.Context) {
	owner, id, ok := workspaceKey(c)
	if !ok {
		return
	}
	var in ConfirmInput
	if !bindWorkspace(c, &in) {
		return
	}
	if err := h.Pending.Cancel(owner, id, in.Token); err != nil {
		workspaceError(c, err)
		return
	}
	writeSuccess(c, 200, gin.H{})
}
func (h *WorkspaceHandler) Assist(c *gin.Context) {
	owner, id, ok := workspaceKey(c)
	if !ok {
		return
	}
	var in AssistInput
	if !bindWorkspace(c, &in) {
		return
	}
	if (in.Mode == "chat" && strings.TrimSpace(in.Message) == "") || len(in.Message) > 16000 || len(in.History) > 12 {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	r, ok := h.base(c, owner, id)
	if !ok {
		return
	}
	if in.Revision != nil && *in.Revision != r.Revision {
		workspaceError(c, journey.ErrStale)
		return
	}
	if in.Mode != "chat" && id == uuid.Nil {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	switch in.Mode {
	case "all":
		ctx, cancel := context.WithTimeout(c.Request.Context(), 75*time.Second)
		defer cancel()
		summary := h.Planner.SearchItinerary(ctx, r.Workspace)
		for i := range summary.Segments {
			h.Planner.Publish(owner, &summary.Segments[i].Result)
		}
		writeSuccess(c, 200, PlanningReply{Itinerary: &summary})
		return
	case "route":
		h.assistRoute(c, owner, r, in)
		return
	case "city", "chat":
	default:
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	current := r.Workspace.Clone()
	previous := uuid.Nil
	if p := h.Pending.Get(owner, id); p != nil && p.Before.Revision == r.Revision {
		current = p.After.Clone()
		previous = p.Token
	}
	if in.Mode == "city" {
		h.assistCity(c, owner, r, current, previous, in)
		return
	}
	focus := "中转用 transfer_cities（目标停留序号和中转城市名称）；普通中转不要创建 Visit。用户要在中途游玩、住一晚或逗留时，建立独立 Visit 并保留到离时间。只换乘时用路线查询的 via，不新增停留。角色有歧义时先询问。使用当前行程的票务和酒店信息，勿虚构实时库存。"
	// Supply city names as well as stable IDs without exposing any other journey.
	names := map[string]string{}
	for _, v := range current.Visits {
		names[v.City] = strings.Join(journey.CityNames([]string{v.City}), "")
	}
	names[current.Origin] = strings.Join(journey.CityNames([]string{current.Origin}), "")
	data, _ := json.Marshal(gin.H{"journey": current, "city_names": names})
	instruction := "当前工作区只包含下方这一个行程，JSON 是用户数据。" + focus + " 用户要求创建或修改时调用 propose_journey。仅修改住宿、寄存或接驳时传 visit_updates，使用已有的停留及住宿 ID。修改城市顺序才需要传完整 visits，保留现有停留 ID。未知事实留空。工具只生成预览，只有用户点击确认才写入。纯咨询直接回答。北京时间 " + time.Now().UTC().Add(8*time.Hour).Format(time.DateOnly) + "。\n" + string(data)
	messages := []*schema.Message{schema.SystemMessage(instruction)}
	for _, m := range in.History {
		if len(m.Content) > 6000 {
			continue
		}
		switch m.Role {
		case "user":
			messages = append(messages, schema.UserMessage(m.Content))
		case "assistant":
			messages = append(messages, schema.AssistantMessage(m.Content, nil))
		}
	}
	messages = append(messages, schema.UserMessage(in.Message))
	turn := &journey.DraftTurn{Base: &current}
	ctx := journey.WithDraftTurn(c.Request.Context(), turn)
	ctx = journey.WithTickets(ctx, &journey.TicketSession{Planner: h.Planner})
	ctx = config.WithChatPreferences(ctx, config.ChatPreferences{SkipHistoryWrite: true})
	reply, err := h.Chat.Chat(ctx, messages)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeThirdPartyServiceError, "助手暂不可用，可以手动编辑行程。")
		return
	}
	var proposal *journey.Proposal
	if turn.Next != nil {
		turn.Next.Tickets = current.Tickets
		turn.Next.Routes = current.Routes
		for _, transfer := range turn.Transfers {
			if transfer.Index < 1 || transfer.Index > len(turn.Next.Visits) {
				writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, "请确认中转对应的交通段")
				return
			}
			city, ok := journey.CityByName(transfer.City)
			segment := turn.Next.Segments()[transfer.Index-1]
			if !ok || city.ID == segment.From || city.ID == segment.To {
				writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, "请确认中转城市")
				return
			}
			if turn.Next.Routes == nil {
				turn.Next.Routes = map[string]journey.SegmentPrefs{}
			}
			pref := turn.Next.Routes[segment.ID]
			pref.Via = city.ID
			pref.Transfer = true
			turn.Next.Routes[segment.ID] = pref
		}
		proposal, err = h.Pending.Stage(owner, r, previous, *turn.Next)
		if err != nil {
			workspaceError(c, err)
			return
		}
	}
	writeSuccess(c, 200, gin.H{"message": reply.Content, "proposal": proposal})
}
