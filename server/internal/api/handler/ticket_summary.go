package handler

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
)

const routeInstructions = `先调用 write_plan。constraints 只填用户本次明确表达的变更，不复制表单，不填默认值。起终点和行程到离时间不可更改。
如有 from_access 或 to_access，使用其中已确认的地址或坐标分析接驳。lodging_hint 只有区域或候选名称。大件行李偏好不决定市内寄存。rail_notices 里的近期班次只用于远期参考，不能作为可选报价。
允许中转用 allow_transfer=true，仅直达用 direct_only=true，偏好直达用 prefer_direct。必经或指定城市用 via；“最好、尽量经过”只用 preferred_via，不能变成必经。空铁联运用 prefer_air_rail=true。交通方式 rail 或 flight；两者均可时在 clear_fields 加 transport。限定席别用 seat_types，优先席别用 preferred_seats。
日期可改，用 travel_date（YYYY-MM-DD），时间用完整北京时间 YYYY-MM-DDTHH:MM。预算用人民币元 max_budget_cny。排序用 price、time 或 value。取消已有约束或明确取消勾选时用 clear_fields（例如 budget_fen、via、area、luggage、avoid_early），不要猜测。
严格区分普通中转（最多360分钟）、用户明确指定的一次长时间停留（extended_stay=true，via 必填，最多1440分钟）和需拆分的多日旅行。停留半天用240至720分钟。两晚睡卧铺必须用 transport=rail、seat_types=["卧铺"]，不能降级为偏好、座位或飞机。只有限定具体卧铺类型时才细分。
逐程描述用 leg_windows 数组，按顺序每程一个对象。depart_from、depart_to、arrive_from、arrive_to 均为北京时间 HH:MM，overnight=true 表示次日到，seats 为该程席别。早上06:00至09:59，上午08:00至11:59，下午12:00至17:59，晚上18:00至23:59，凌晨00:00至05:59。四点以后从中转城市出发只设第二程 depart_from，不得写入全程最早出发。保留用户明确的时间上下界。不能满足时说明冲突，不可放宽为普通查询。
按 write_plan 返回的最终条件查票。mode=transfer 调用 find_split_ticket_plans，否则调用 search_direct_tickets。核实推荐后只返回本轮候选的 plan_id，通常一个，需比较时至多三个，按推荐顺序。服务端会用这些 ID 生成带班次和金额的正文。禁止改写行程。`

var ticketIDPattern = regexp.MustCompile(`\btp_[0-9a-f]{8}\b`)

// The model selects offers. Display times, prices and terminals from the same search snapshot.
func ticketSummary(session *journey.TicketSession, result journey.Result, reply string) string {
	if len(result.Options) == 0 {
		if len(result.RailNotices) > 0 && result.Stats.Failures == 0 {
			return "铁路尚未进入常规预售期。"
		}
		if result.Stats.Failures > 0 {
			return "部分票源未返回有效报价，暂时无法确认有无可用方案。"
		}
		if len(result.Direct) > 0 {
			return "暂无符合中转条件的方案，可查看直达备选。"
		}
		return "暂无符合条件的可选班次。"
	}
	var choices []journey.Option
	seen := map[string]bool{}
	for _, id := range ticketIDPattern.FindAllString(reply, -1) {
		if seen[id] {
			continue
		}
		if offer, ok := session.Lookup(id); ok {
			choices = append(choices, offer.Option)
			seen[id] = true
			if len(choices) == 3 {
				break
			}
		}
	}
	if len(choices) == 0 {
		choices = result.Options[:1]
	}
	var summaries []string
	for _, o := range choices {
		summaries = append(summaries, formatTicket(o))
	}
	return strings.Join(summaries, "\n\n")
}

func ticketAmount(fen int) string {
	if fen%100 == 0 {
		return fmt.Sprintf("¥%d", fen/100)
	}
	return fmt.Sprintf("¥%.2f", float64(fen)/100)
}

func ticketTerminal(t journey.Terminal) string {
	name := t.Name
	if name == "" {
		name = t.ID
	}
	if cities := journey.CityNames([]string{t.City}); len(cities) > 0 && !strings.Contains(name, cities[0]) {
		return cities[0] + name
	}
	return name
}

func formatTicket(o journey.Option) string {
	title := map[string]string{"rail": "直达火车", "flight": "直达航班", "rail_transfer": "铁路中转", "flight_transfer": "航班中转", "air_rail": "空铁联运"}[o.Category()]
	duration := fmt.Sprintf("%d 分钟", o.ElapsedMinutes)
	if o.ElapsedMinutes >= 60 {
		duration = fmt.Sprintf("%d 小时", o.ElapsedMinutes/60)
		if o.ElapsedMinutes%60 != 0 {
			duration += fmt.Sprintf(" %d 分钟", o.ElapsedMinutes%60)
		}
	}
	lines := []string{"**" + title + " · " + ticketAmount(o.FareFen) + "** · " + duration}
	for i, l := range o.Legs {
		dep, arr := l.Departs.In(journey.Clock()), l.Arrives.In(journey.Clock())
		end := "15:04"
		if dep.Format(time.DateOnly) != arr.Format(time.DateOnly) {
			end = "01/02 15:04"
		}
		detail := l.ID
		if l.Seat != "" {
			detail += " · " + l.Seat
		}
		if len(o.Legs) > 1 {
			detail += " · " + ticketAmount(l.FareFen)
		}
		lines = append(lines, fmt.Sprintf("- %s → %s · %s，%s–%s", ticketTerminal(l.From), ticketTerminal(l.To), detail, dep.Format("01/02 15:04"), arr.Format(end)))
		if i < len(o.Connections) {
			c := o.Connections[i]
			note := fmt.Sprintf("同站换乘 %d 分钟", c.WaitMinutes)
			if c.ExtendedStay {
				city := strings.Join(journey.CityNames([]string{l.To.City}), "")
				note = fmt.Sprintf("%s停留 %d 小时 %d 分钟", city, c.WaitMinutes/60, c.WaitMinutes%60)
			} else if c.TravelMinutes > 0 {
				note = fmt.Sprintf("跨站换乘 %d 分钟", c.WaitMinutes)
			}
			if c.TravelMinutes > 0 {
				note += fmt.Sprintf("，预计接驳 %d 分钟", c.TravelMinutes)
				if c.FareFen == 0 {
					note += "，接驳费另计"
				} else {
					note += "，含接驳费 " + ticketAmount(c.FareFen)
				}
			}
			if c.WaitMinutes-c.TravelMinutes-c.BufferMinutes < 20 {
				note += "，时间较紧"
			}
			lines = append(lines, "- "+note)
		}
	}
	return strings.Join(lines, "\n")
}
