package asyncjob

import "testing"

func TestBuildAsyncPresentationExtractsValidPlanJSON(t *testing.T) {
	result := "前文\n```json plan_presentation\n" + validPresentationJSON() + "\n```\n摘要"

	presentation := BuildAsyncPresentation(result)
	if presentation == nil {
		t.Fatal("presentation is nil")
	}
	if presentation.SchemaVersion != PresentationSchemaVersion {
		t.Fatalf("schema version = %q", presentation.SchemaVersion)
	}
	if len(presentation.TicketOptions) != 1 {
		t.Fatalf("ticket options len = %d, want 1", len(presentation.TicketOptions))
	}
	if presentation.TicketOptions[0].Label != "方案 A：经南京南中转" {
		t.Fatalf("ticket option label = %q", presentation.TicketOptions[0].Label)
	}
	if stripped := StripPlanPresentationBlocks(result); stripped == result || stripped == "" {
		t.Fatalf("strip result = %q", stripped)
	}
}

func TestBuildAsyncPresentationRejectsToolStatusAsTicketOption(t *testing.T) {
	result := "```json plan_presentation\n" + `{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "北京到大连",
  "summary": "包含非法方案",
  "notices": [],
  "ticket_options": [{
    "id": "bad",
    "label": "方案时效性：MCP 工具调用状态可能变化",
    "route_summary": "等待补充线路细节",
    "transfer_count": 1
  }],
  "timeline_sections": []
}` + "\n```"

	presentation := BuildAsyncPresentation(result)
	if presentation == nil {
		t.Fatal("presentation is nil")
	}
	if len(presentation.TicketOptions) != 0 {
		t.Fatalf("ticket options len = %d, want 0", len(presentation.TicketOptions))
	}
	if len(presentation.Notices) == 0 || presentation.Notices[0].Title != "结果结构化失败" {
		t.Fatalf("unexpected notices: %+v", presentation.Notices)
	}
}

func TestBuildAsyncPresentationAllowsNoLiveTicketOptions(t *testing.T) {
	result := "```json plan_presentation\n" + `{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "北京到大连",
  "summary": "实时票源暂不可用",
  "notices": [{"title": "数据不可用声明", "body": "12306 实时票源暂不可用。"}],
  "ticket_options": [],
  "timeline_sections": [],
  "source_status": {"live_data_available": false, "description": "实时票源暂不可用"}
}` + "\n```"

	presentation := BuildAsyncPresentation(result)
	if presentation == nil {
		t.Fatal("presentation is nil")
	}
	if len(presentation.TicketOptions) != 0 {
		t.Fatalf("ticket options len = %d, want 0", len(presentation.TicketOptions))
	}
	if presentation.SourceStatus == nil || presentation.SourceStatus.LiveDataAvailable {
		t.Fatalf("source status = %+v", presentation.SourceStatus)
	}
}

func validPresentationJSON() string {
	return `{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "北京到大连车票规划",
  "summary": "推荐经南京南中转。",
  "notices": [{"title": "重要提示", "body": "价格与余票以官方渠道为准。", "tone": "warning"}],
  "ticket_options": [{
    "id": "plan_a",
    "label": "方案 A：经南京南中转",
    "recommendation_level": "recommended",
    "route_summary": "北京南 -> 南京南 -> 大连北",
    "estimated_price": "约 1150-1450 元",
    "estimated_duration": "约 6 小时 45 分",
    "transfer_count": 1,
    "reliability": "高",
    "risks": ["需要复核开售日"],
    "legs": [{
      "from": "北京南",
      "to": "南京南",
      "train_number": "G1",
      "depart_at": "08:00",
      "arrive_at": "11:30"
    }]
  }],
  "timeline_sections": [{"title": "路线", "items": [{"title": "北京南出发"}]}],
  "source_status": {"live_data_available": true, "description": "已基于候选数据整理"}
}`
}
