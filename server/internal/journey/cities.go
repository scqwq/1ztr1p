package journey

import (
	"slices"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type City struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
	hub     int
	airport bool
}

// City centers are approximate. The demo provider does not model real terminals.
var cities = []City{
	{"beijing", "北京", 116.407, 39.904, 3, true},
	{"shanghai", "上海", 121.474, 31.230, 3, true},
	{"guangzhou", "广州", 113.264, 23.129, 3, true},
	{"changsha", "长沙", 112.939, 28.228, 3, true},
	{"wuhan", "武汉", 114.305, 30.593, 3, true},
	{"nanning", "南宁", 108.367, 22.817, 2, true},
	{"zhengzhou", "郑州", 113.625, 34.747, 3, true},
	{"hangzhou", "杭州", 120.155, 30.274, 3, true},
	{"nanjing", "南京", 118.797, 32.060, 3, true},
	{"hefei", "合肥", 117.227, 31.821, 2, true},
	{"nanchang", "南昌", 115.858, 28.683, 2, true},
	{"jinan", "济南", 117.120, 36.652, 2, true},
	{"tianjin", "天津", 117.201, 39.084, 2, true},
	{"shijiazhuang", "石家庄", 114.515, 38.043, 2, true},
	{"taiyuan", "太原", 112.549, 37.870, 2, true},
	{"xian", "西安", 108.940, 34.341, 3, true},
	{"chengdu", "成都", 104.067, 30.572, 3, true},
	{"chongqing", "重庆", 106.551, 29.563, 3, true},
	{"guiyang", "贵阳", 106.630, 26.647, 2, true},
	{"kunming", "昆明", 102.833, 24.880, 3, true},
	{"fuzhou", "福州", 119.296, 26.075, 2, true},
	{"xiamen", "厦门", 118.090, 24.480, 2, true},
	{"shenzhen", "深圳", 114.057, 22.543, 3, true},
	{"changchun", "长春", 125.324, 43.817, 2, true},
	{"dalian", "大连", 121.615, 38.915, 2, true},
	{"shenyang", "沈阳", 123.432, 41.805, 2, true},
	{"harbin", "哈尔滨", 126.535, 45.803, 2, true},
	{"qingdao", "青岛", 120.383, 36.067, 2, true},
	{"ningbo", "宁波", 121.551, 29.874, 2, true},
	{"suzhou", "苏州", 120.585, 31.299, 1, false},
	{"xuzhou", "徐州", 117.184, 34.261, 1, true},
	{"yueyang", "岳阳", 113.129, 29.357, 1, false},
	{"hengyang", "衡阳", 112.572, 26.894, 1, true},
	{"shaoguan", "韶关", 113.598, 24.810, 1, false},
	{"guilin", "桂林", 110.291, 25.274, 1, true},
	{"liuzhou", "柳州", 109.415, 24.325, 1, true},
}

func Cities() []City { return slices.Clone(cities) }

func findCity(id string) (City, bool) {
	for _, city := range cities {
		if city.ID == id {
			return city, true
		}
	}
	return City{}, false
}

func (c City) point() model.GeoPoint {
	return model.GeoPoint{Lng: c.Lng, Lat: c.Lat}
}

func CityNames(ids []string) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if city, ok := findCity(id); ok {
			names = append(names, city.Name)
		}
	}
	return names
}

func titleFor(req Request) string {
	path := []string{req.Origin}
	if req.Mode == ModeTour {
		path = append(path, req.Stopovers...)
	} else if req.Via != "" {
		path = append(path, req.Via)
	}
	path = append(path, req.Destination)
	return strings.Join(CityNames(path), " → ")
}
