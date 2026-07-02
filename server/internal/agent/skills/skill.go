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
	JSONOutputAddonSkill      = addon.JSONOutputAddonSkill
)

type Definition = catalog.Definition

// Registry 是内存中的技能注册表，统一管理所有主技能和 addon 技能。
type Registry struct {
	definitions map[string]Definition
}

// NewRegistry 会把 primary 和 addon 两套定义合并成一张按名字索引的注册表。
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

// Definition 根据技能名返回定义，以及该技能是否存在。
func (r Registry) Definition(name string) (Definition, bool) {
	def, ok := r.definitions[name]
	return def, ok
}

// MustDefinition 适用于调用方已经能保证技能名合法的场景。
func (r Registry) MustDefinition(name string) Definition {
	return r.definitions[name]
}

// PrimaryDefinitions 返回所有主技能，并按优先级从高到低排序。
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

// AddonDefinitions 返回所有 addon 技能，并按名字排序，保证输出稳定。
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

// IsValidPrimary 判断一个名字是否存在，且属于主技能。
func (r Registry) IsValidPrimary(name string) bool {
	def, ok := r.definitions[name]
	return ok && !def.Addon
}

// IsValidAddon 判断一个名字是否存在，且属于 addon 技能。
func (r Registry) IsValidAddon(name string) bool {
	def, ok := r.definitions[name]
	return ok && def.Addon
}
