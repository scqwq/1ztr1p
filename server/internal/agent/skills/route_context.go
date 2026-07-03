package skill

import "context"

type selectedReferencesContextKey struct{}

func WithSelectedSkillReferences(ctx context.Context, route RouteResult) context.Context {
	if len(route.References) == 0 {
		return ctx
	}

	cloned := make(map[string][]string, len(route.References))
	for skillName, references := range route.References {
		if len(references) == 0 {
			continue
		}
		items := make([]string, len(references))
		copy(items, references)
		cloned[skillName] = items
	}
	if len(cloned) == 0 {
		return ctx
	}
	return context.WithValue(ctx, selectedReferencesContextKey{}, cloned)
}

func selectedReferencesFromContext(ctx context.Context) map[string][]string {
	if ctx == nil {
		return nil
	}
	value, _ := ctx.Value(selectedReferencesContextKey{}).(map[string][]string)
	return value
}
