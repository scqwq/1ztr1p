package skill

import (
	"context"
	"fmt"
	"path"
	"strings"

	einoskill "github.com/cloudwego/eino/adk/middlewares/skill"
)

func buildEmbeddedSkillResult(ctx context.Context, skill einoskill.Skill, _ string) (string, error) {
	var b strings.Builder
	b.WriteString("The following content is from the skill `")
	b.WriteString(skill.Name)
	b.WriteString("`.\n")
	b.WriteString("Base directory: ")
	b.WriteString(skill.BaseDirectory)
	b.WriteString("\n\n")
	b.WriteString(skill.Content)

	references := selectedReferencesFromContext(ctx)
	if len(references) == 0 {
		return b.String(), nil
	}

	businessName := skillBusinessName(skill.Name)
	selected := references[businessName]
	if len(selected) == 0 {
		return b.String(), nil
	}

	registry := NewRegistry()
	b.WriteString("\n\nSelected references for this request:\n")
	for _, referenceName := range selected {
		reference, ok := registry.Reference(businessName, referenceName)
		if !ok {
			continue
		}
		filePath := path.Join(strings.TrimPrefix(skill.BaseDirectory, "embedded://"), reference.File)
		content, err := readEmbeddedReference(filePath)
		if err != nil {
			return "", fmt.Errorf("read embedded reference %s: %w", filePath, err)
		}
		b.WriteString("\n## ")
		b.WriteString(reference.Title)
		b.WriteString("\n\n")
		b.WriteString(renderSkillTemplate(content, runtimeSkillTemplateDataFromContext(ctx)))
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()), nil
}

func skillBusinessName(einoName string) string {
	registry := NewRegistry()
	for _, def := range registry.Definitions() {
		if def.EinoSkill == einoName {
			return def.Name
		}
	}
	return ""
}
