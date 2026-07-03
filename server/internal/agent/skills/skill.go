package skill

import (
	"sort"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/skills/catalog"
)

type Definition = catalog.Definition
type ReferenceDefinition = catalog.ReferenceDefinition

type Registry struct {
	definitions map[string]Definition
}

func NewRegistry() Registry {
	definitions := make(map[string]Definition)
	for _, def := range builtinDefinitions() {
		definitions[def.Name] = def
	}
	return Registry{definitions: definitions}
}

func (r Registry) Definition(name string) (Definition, bool) {
	def, ok := r.definitions[name]
	return def, ok
}

func (r Registry) MustDefinition(name string) Definition {
	return r.definitions[name]
}

func (r Registry) Definitions() []Definition {
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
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

func (r Registry) RoutableDefinitions() []Definition {
	return r.Definitions()
}

func (r Registry) Reference(skillName string, referenceName string) (ReferenceDefinition, bool) {
	def, ok := r.definitions[skillName]
	if !ok {
		return ReferenceDefinition{}, false
	}
	for _, reference := range def.References {
		if reference.Name == referenceName {
			return reference, true
		}
	}
	return ReferenceDefinition{}, false
}

func (r Registry) IsValidSkill(name string) bool {
	_, ok := r.definitions[name]
	return ok
}

func (r Registry) IsValidReference(skillName string, referenceName string) bool {
	_, ok := r.Reference(skillName, referenceName)
	return ok
}
