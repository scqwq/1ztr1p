package asyncjob

import "testing"

func TestParseTripRouteAcceptsValidJSON(t *testing.T) {
	result := "摘要\n```json trip_route\n" + validTripRouteJSON() + "\n```\n"
	route, err := ParseTripRoute(result)
	if err != nil {
		t.Fatalf("ParseTripRoute() error = %v", err)
	}
	if len(route.Days) != 1 || route.Days[0].Stops[0].Name != "星海广场" {
		t.Fatalf("route = %+v", route)
	}
	if stripped := StripTripRouteBlocks(result); stripped == result || stripped == "" {
		t.Fatalf("StripTripRouteBlocks() = %q", stripped)
	}
}

func TestParseTripRouteRejectsInvalidShapes(t *testing.T) {
	tests := []struct {
		name   string
		result string
	}{
		{
			name:   "missing fence",
			result: validTripRouteJSON(),
		},
		{
			name:   "invalid json",
			result: "```json trip_route\n{\"days\":[}\n```",
		},
		{
			name:   "multiple blocks",
			result: "```json trip_route\n" + validTripRouteJSON() + "\n```\n```json trip_route\n" + validTripRouteJSON() + "\n```",
		},
		{
			name: "unknown field",
			result: "```json trip_route\n" + `{
  "destination":"大连市",
  "title":"大连路线",
  "summary":"摘要",
  "days":[{"date":"2026-07-04","label":"Day 1","theme":"海边","stops":[{"id":"s1","index":1,"name":"星海广场","category":"景点","start_time":"09:00","end_time":"11:00","duration":"2小时","description":"慢逛","lat":38.880426,"lng":121.588739,"extra":"bad"}]}]
}` + "\n```",
		},
		{
			name: "empty stops",
			result: "```json trip_route\n" + `{
  "destination":"大连市",
  "title":"大连路线",
  "summary":"摘要",
  "days":[{"date":"2026-07-04","label":"Day 1","theme":"海边","stops":[]}]
}` + "\n```",
		},
		{
			name: "invalid coordinates",
			result: "```json trip_route\n" + `{
  "destination":"大连市",
  "title":"大连路线",
  "summary":"摘要",
  "days":[{"date":"2026-07-04","label":"Day 1","theme":"海边","stops":[{"id":"s1","index":1,"name":"星海广场","category":"景点","start_time":"09:00","end_time":"11:00","duration":"2小时","description":"慢逛","lat":0,"lng":0}]}]
}` + "\n```",
		},
		{
			name: "bad segment reference",
			result: "```json trip_route\n" + `{
  "destination":"大连市",
  "title":"大连路线",
  "summary":"摘要",
  "days":[{"date":"2026-07-04","label":"Day 1","theme":"海边","stops":[{"id":"s1","index":1,"name":"星海广场","category":"景点","start_time":"09:00","end_time":"11:00","duration":"2小时","description":"慢逛","lat":38.880426,"lng":121.588739}],"segments":[{"from_id":"s1","to_id":"missing","mode":"walk","duration":"12分钟"}]}]
}` + "\n```",
		},
		{
			name: "tool status text",
			result: "```json trip_route\n" + `{
  "destination":"大连市",
  "title":"大连路线",
  "summary":"摘要",
  "days":[{"date":"2026-07-04","label":"Day 1","theme":"海边","stops":[{"id":"s1","index":1,"name":"星海广场","category":"正在调用工具","start_time":"09:00","end_time":"11:00","duration":"2小时","description":"慢逛","lat":38.880426,"lng":121.588739}]}]
}` + "\n```",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseTripRoute(tt.result); err == nil {
				t.Fatal("ParseTripRoute() error = nil, want error")
			}
		})
	}
}

func validTripRouteJSON() string {
	return `{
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
        },
        {
          "id": "day1_stop2",
          "index": 2,
          "name": "星海公园",
          "category": "公园",
          "start_time": "11:10",
          "end_time": "12:30",
          "duration": "1.5 小时",
          "description": "沿海散步。",
          "lat": 38.877557,
          "lng": 121.570028
        }
      ],
      "segments": [
        {
          "from_id": "day1_stop1",
          "to_id": "day1_stop2",
          "mode": "walk",
          "duration": "16 分钟",
          "distance_meters": 1200
        }
      ]
    }
  ],
  "source_status": {
    "live_data_available": true,
    "description": "基于可用地点信息生成。"
  }
}`
}
