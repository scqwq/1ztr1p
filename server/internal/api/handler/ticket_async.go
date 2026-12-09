package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"text/template"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TicketAsyncHandler struct {
	manager    *asyncjob.Manager
	mapService *mapsearch.Service
}

type ticketPromptData struct {
	Dest           string
	Arrival        string
	TravelDate     string
	Preference     string
	AcceptTransfer bool
	Budget         string
	SeatTypes      string
	LatestArrival  string
	Notes          string
	RequestJSON    string
}

const ticketAsyncPromptTemplate = `
智能查询车票路线。

用户输入结构：
{{.RequestJSON}}

dest: {{.Dest}}
arrival: {{.Arrival}}
travel_date: {{.TravelDate}}
preference: {{.Preference}}
accept_transfer: {{.AcceptTransfer}}
budget: {{.Budget}}
seat_types: {{.SeatTypes}}
latest_arrival: {{.LatestArrival}}
notes: {{.Notes}}

tool_flow:
1. 先调用 write_plan 抽取出发地、到达地、日期、预算、座席、时间窗和中转偏好。
2. 再调用可用的 12306 MCP 车票工具查询直达、不同中转站、不同分段路线候选；实时工具不可用时必须说明不确定性，禁止编造票源。
3. 将真实候选归一化后传给 search_direct_tickets 和 find_split_ticket_plans。
4. 推荐前必须调用 validate_ticket_plan；未通过校验的方案不得进入最终 choices。

final_json_contract:
最终答案必须包含且只包含一个严格 fenced JSON 块，标签为 ticket_choices：
` + "```json ticket_choices" + `
{
  "choices": [
    {
      "dest": "北京南",
      "arrival": "上海虹桥",
      "time": "2026-07-10 08:20-14:10",
      "train_number": "G123",
      "seat": "二等座",
      "price": "698元",
      "duration": "5小时50分",
      "risk": "需复核余票",
      "source": "12306 MCP",
      "segments": [
        {
          "from": "北京南",
          "to": "南京南",
          "train_number": "G123",
          "time": "2026-07-10 08:20-12:10",
          "seat": "二等座",
          "price": "553元",
          "duration": "3小时50分"
        },
        {
          "from": "南京南",
          "to": "上海虹桥",
          "train_number": "G456",
          "time": "2026-07-10 13:00-14:10",
          "seat": "二等座",
          "price": "145元",
          "duration": "1小时10分"
        }
      ]
    }
  ]
}
` + "```" + `
choices 只能放真实且已校验的候选方案；不要把工具调用、工具状态、数据不可用声明、校验过程或 source_status 放进 choices。
直达方案可以省略 segments；中转方案必须提供按全程顺序排列的 segments，每段只描述真实的 from/to、车次、时间、座席、价格和耗时。
如果没有实时票源或没有通过 validate_ticket_plan 的候选，不要编造 choices；在普通中文摘要里说明失败原因。
`

func NewTicketAsyncHandler(manager *asyncjob.Manager, maps ...*mapsearch.Service) *TicketAsyncHandler {
	handler := &TicketAsyncHandler{manager: manager}
	if len(maps) > 0 {
		handler.mapService = maps[0]
	}
	return handler
}

func (h *TicketAsyncHandler) Create(c *gin.Context) {
	var req model.TicketAsyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	if err := validateTicketAsyncRequest(req); err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}

	prompt, err := BuildTicketAsyncPrompt(req)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInternalServerError, err.Error())
		return
	}
	payload, err := json.Marshal(req)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInternalServerError, err.Error())
		return
	}
	messages := []*schema.Message{{Role: schema.User, Content: prompt}}
	if len(req.TransferArea) != 0 {
		service := h.mapService.ForAPIKey(c.GetHeader(middleware.WebMapKeyHeader))
		snapshot := h.manager.SubmitScopedTicket(userID, req.ConversationID, messages, ticketAsyncTitle(req), payload, req.TransferArea, service.StationPoint)
		writeSuccess(c, http.StatusAccepted, snapshot)
		return
	}
	snapshot := h.manager.SubmitTicketWithTitle(userID, req.ConversationID, messages, ticketAsyncTitle(req), payload)
	writeSuccess(c, http.StatusAccepted, snapshot)
}

func BuildTicketAsyncPrompt(req model.TicketAsyncRequest) (string, error) {
	data := ticketPromptData{
		Dest:           strings.TrimSpace(req.Dest),
		Arrival:        strings.TrimSpace(req.Arrival),
		TravelDate:     strings.TrimSpace(req.TravelDate),
		Preference:     defaultString(req.Preference, "价格、耗时、换乘次数和可靠性综合最优"),
		AcceptTransfer: req.AcceptTransfer,
		Budget:         optionalString(req.MaxBudgetCNY),
		SeatTypes:      strings.TrimSpace(req.SeatTypes),
		LatestArrival:  strings.TrimSpace(req.LatestArrival),
		Notes:          strings.TrimSpace(req.Notes),
	}
	requestJSON, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return "", err
	}
	data.RequestJSON = string(requestJSON)
	if len(req.TransferArea) != 0 {
		data.Notes += "。四边形限制仅适用于换乘站。车次发生改变时，请完整列出每段及准确站名。"
	}

	tpl, err := template.New("ticket_async_prompt").Parse(ticketAsyncPromptTemplate)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func validateTicketAsyncRequest(req model.TicketAsyncRequest) error {
	if len(req.TransferArea) != 0 && !model.ValidTransferArea(req.TransferArea) {
		return errors.New("起点、终点和两侧边界必须构成一个有效四边形")
	}
	dest := strings.TrimSpace(req.Dest)
	arrival := strings.TrimSpace(req.Arrival)
	if dest == "" {
		return errors.New("dest is required")
	}
	if arrival == "" {
		return errors.New("arrival is required")
	}
	if strings.EqualFold(dest, arrival) {
		return errors.New("dest and arrival cannot be the same")
	}
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(req.TravelDate)); err != nil {
		return errors.New("travel_date must be YYYY-MM-DD")
	}
	if req.ConversationID != nil && strings.TrimSpace(*req.ConversationID) != "" {
		if _, err := uuid.Parse(strings.TrimSpace(*req.ConversationID)); err != nil {
			return errors.New("invalid conversation_id")
		}
	}
	return nil
}

func defaultString(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func ticketAsyncTitle(req model.TicketAsyncRequest) string {
	dest := strings.TrimSpace(req.Dest)
	arrival := strings.TrimSpace(req.Arrival)
	if dest == "" || arrival == "" {
		return "车票规划"
	}
	return dest + " 到 " + arrival + " 车票规划"
}
