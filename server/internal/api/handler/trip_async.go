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
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TripAsyncHandler struct {
	manager *asyncjob.Manager
}

type tripPromptData struct {
	Dest        string
	StartDate   string
	EndDate     string
	Preferences string
	Notes       string
	RequestJSON string
}

const tripAsyncPromptTemplate = `
智能规划旅行路线。

用户输入结构：
{{.RequestJSON}}

dest: {{.Dest}}
start_date: {{.StartDate}}
end_date: {{.EndDate}}
preferences: {{.Preferences}}
notes: {{.Notes}}

planning_policy:
1. 先理解目的地、日期和旅行偏好，必要时调用城市搜索、地点搜索、天气、路线等可用工具补充信息。
2. 输出应优先包含可执行地点顺序、地图坐标、每日路线段、游玩类别、建议时间段和停留时长。
3. 不要编造实时库存、票源、营业状态或天气结论；实时数据缺失时在普通中文摘要中说明不确定性。
4. 最终结构化 route 只能放用户可直接查看的地点和路线，不要放工具调用、工具状态、校验过程或数据不可用声明。
5. 地图展示用地点必须使用真实可验证坐标；没有坐标时不要编造。

final_json_contract:
最终答案必须包含且只包含一个严格 fenced JSON 块，标签为 trip_route：
` + "```json trip_route" + `
{
  "destination": "大连市",
  "title": "大连 1 日滨海路线",
  "summary": "围绕星海湾安排的轻量路线。",
  "days": [
    {
      "date": "2026-07-04",
      "label": "Day 1",
      "theme": "星海湾沿海",
      "stops": [
        {
          "id": "day1_stop1",
          "index": 1,
          "name": "星海广场",
          "category": "城市地标",
          "start_time": "09:00",
          "end_time": "11:00",
          "duration": "2 小时",
          "description": "适合上午慢逛的滨海广场。",
          "lat": 38.880426,
          "lng": 121.588739,
          "poi_id": "amap:B019B13TYL"
        }
      ],
      "segments": []
    }
  ],
  "source_status": {
    "live_data_available": true,
    "description": "基于可用地点信息生成。"
  }
}
` + "```" + `
days 至少 1 天；每天 stops 至少 1 条；id、index、name、category、start_time、end_time、duration、description、lat、lng 都必须存在。
`

func NewTripAsyncHandler(manager *asyncjob.Manager) *TripAsyncHandler {
	return &TripAsyncHandler{manager: manager}
}

func (h *TripAsyncHandler) Create(c *gin.Context) {
	var req model.TripAsyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	if err := validateTripAsyncRequest(req); err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}

	prompt, err := BuildTripAsyncPrompt(req)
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
	snapshot := h.manager.SubmitTrip(userID, req.ConversationID, messages, tripAsyncTitle(req), payload)
	writeSuccess(c, http.StatusAccepted, snapshot)
}

func BuildTripAsyncPrompt(req model.TripAsyncRequest) (string, error) {
	data := tripPromptData{
		Dest:        strings.TrimSpace(req.Dest),
		StartDate:   strings.TrimSpace(req.StartDate),
		EndDate:     strings.TrimSpace(req.EndDate),
		Preferences: strings.Join(cleanStringList(req.Preferences), "、"),
		Notes:       strings.TrimSpace(req.Notes),
	}
	requestJSON, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return "", err
	}
	data.RequestJSON = string(requestJSON)

	tpl, err := template.New("trip_async_prompt").Parse(tripAsyncPromptTemplate)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func validateTripAsyncRequest(req model.TripAsyncRequest) error {
	if strings.TrimSpace(req.Dest) == "" {
		return errors.New("dest is required")
	}
	if err := validateOptionalDate(req.StartDate, "start_date"); err != nil {
		return err
	}
	if err := validateOptionalDate(req.EndDate, "end_date"); err != nil {
		return err
	}
	if strings.TrimSpace(req.StartDate) != "" && strings.TrimSpace(req.EndDate) != "" {
		start, _ := time.Parse("2006-01-02", strings.TrimSpace(req.StartDate))
		end, _ := time.Parse("2006-01-02", strings.TrimSpace(req.EndDate))
		if end.Before(start) {
			return errors.New("end_date cannot be before start_date")
		}
	}
	if req.ConversationID != nil && strings.TrimSpace(*req.ConversationID) != "" {
		if _, err := uuid.Parse(strings.TrimSpace(*req.ConversationID)); err != nil {
			return errors.New("invalid conversation_id")
		}
	}
	return nil
}

func validateOptionalDate(value string, field string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return errors.New(field + " must be YYYY-MM-DD")
	}
	return nil
}

func tripAsyncTitle(req model.TripAsyncRequest) string {
	dest := strings.TrimSpace(req.Dest)
	if dest == "" {
		return "旅行规划"
	}
	return dest + "旅行规划"
}

func cleanStringList(values []string) []string {
	cleaned := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		cleaned = append(cleaned, value)
	}
	return cleaned
}
