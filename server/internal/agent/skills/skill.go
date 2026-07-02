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

// Registry is the in-memory skill registry for primary and addon skills.
type Registry struct {
	definitions map[string]Definition
}

// NewRegistry merges primary and addon definitions into a name-indexed registry.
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

// Definition returns the definition for a skill name.
func (r Registry) Definition(name string) (Definition, bool) {
	def, ok := r.definitions[name]
	return def, ok
}

// MustDefinition is for callers that already validated the skill name.
func (r Registry) MustDefinition(name string) Definition {
	return r.definitions[name]
}

// PrimaryDefinitions returns all primary skills ordered by descending priority.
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

// AddonDefinitions returns all addon skills ordered by name for stable output.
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

// IsValidPrimary reports whether a name exists and belongs to a primary skill.
func (r Registry) IsValidPrimary(name string) bool {
	def, ok := r.definitions[name]
	return ok && !def.Addon
}

// IsValidAddon reports whether a name exists and belongs to an addon skill.
func (r Registry) IsValidAddon(name string) bool {
	def, ok := r.definitions[name]
	return ok && def.Addon
}
