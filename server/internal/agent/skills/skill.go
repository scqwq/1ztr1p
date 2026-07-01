package skill

import (
	"sort"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/addon"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/primary"
)

const (
	NormalChatSkill       = primary.NormalChatSkill
	TripPlanningSkill     = primary.TripPlanningSkill
	HotelSelectionSkill   = primary.HotelSelectionSkill
	TransportCompareSkill = primary.TransportCompareSkill

	WeatherAddonSkill         = addon.WeatherAddonSkill
	StationDistanceAddonSkill = addon.StationDistanceAddonSkill
	AirportDistanceAddonSkill = addon.AirportDistanceAddonSkill
	BudgetControlAddonSkill   = addon.BudgetControlAddonSkill
)

type Definition = catalog.Definition

// 技能注册表
type Registry struct {
	definitions map[string]Definition
}

// 返回一张填好了默认硬编码数据的注册表
func NewRegistry() Registry {
	definitions := make(map[string]Definition)
	for _, def := range primary.Definitions() {
		definitions[def.Name] = def
	}
	for _, def := range addon.Definitions() {
		definitions[def.Name] = def
	}

	return Registry{definitions: definitions}
}

// 根据技能 id 查询定义，返回"定义 + 是否存在"。
func (r Registry) Definition(name string) (Definition, bool) {
	def, ok := r.definitions[name]
	return def, ok
}

// 调用方已经能保证 name 有效（例如常量，或上游校验过）时，免去写 if !ok { ... } 的样板代码
func (r Registry) MustDefinition(name string) Definition {
	return r.definitions[name]
}

// 获取"主技能列表"，按 优先级降序 返回。
func (r Registry) PrimaryDefinitions() []Definition {
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		if def.Addon {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].Name < out[j].Name
		}
		return out[i].Priority > out[j].Priority
	})
	return out
}

// 获取全部 addon 技能，按名字升序返回。
func (r Registry) AddonDefinitions() []Definition {
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		if !def.Addon {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// 判断一个名字是否为 合法的主技能。
func (r Registry) IsValidPrimary(name string) bool {
	def, ok := r.definitions[name]
	return ok && !def.Addon
}

// 判断一个名字是否为 合法的 Addon 技能。
func (r Registry) IsValidAddon(name string) bool {
	def, ok := r.definitions[name]
	return ok && def.Addon
}
