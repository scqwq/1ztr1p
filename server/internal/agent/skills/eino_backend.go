package skill

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	einoskill "github.com/cloudwego/eino/adk/middlewares/skill"
	"gopkg.in/yaml.v3"
)

//go:embed eino/skills/*/SKILL.md eino/skills/*/references/*.md
var einoSkillFS embed.FS

type embeddedEinoBackend struct {
	skills  map[string]einoskill.Skill
	matters []einoskill.FrontMatter
}

type einoSkillFrontMatter struct {
	Name        string                `yaml:"name"`
	Description string                `yaml:"description"`
	Context     einoskill.ContextMode `yaml:"context"`
	Agent       string                `yaml:"agent"`
	Model       string                `yaml:"model"`
}

// NewEinoBackend loads the Eino-compatible skill documents embedded in this package.
func NewEinoBackend() (einoskill.Backend, error) {
	skills := make(map[string]einoskill.Skill)
	matters := make([]einoskill.FrontMatter, 0)

	err := fs.WalkDir(einoSkillFS, "eino/skills", func(filePath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || path.Base(filePath) != "SKILL.md" {
			return nil
		}

		raw, err := einoSkillFS.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read embedded skill %s: %w", filePath, err)
		}

		fmText, content, err := parseEmbeddedFrontmatter(string(raw))
		if err != nil {
			return fmt.Errorf("parse embedded skill %s: %w", filePath, err)
		}

		var fm einoSkillFrontMatter
		if err := yaml.Unmarshal([]byte(fmText), &fm); err != nil {
			return fmt.Errorf("unmarshal frontmatter %s: %w", filePath, err)
		}
		if strings.TrimSpace(fm.Name) == "" {
			return fmt.Errorf("embedded skill %s has empty name", filePath)
		}

		skill := einoskill.Skill{
			FrontMatter: einoskill.FrontMatter{
				Name:        fm.Name,
				Description: fm.Description,
				Context:     fm.Context,
				Agent:       fm.Agent,
				Model:       fm.Model,
			},
			Content:       strings.TrimSpace(content),
			BaseDirectory: "embedded://" + path.Dir(filePath),
		}
		skills[skill.Name] = skill
		matters = append(matters, skill.FrontMatter)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(matters, func(i, j int) bool {
		return matters[i].Name < matters[j].Name
	})

	return &embeddedEinoBackend{
		skills:  skills,
		matters: matters,
	}, nil
}

func (b *embeddedEinoBackend) List(_ context.Context) ([]einoskill.FrontMatter, error) {
	out := make([]einoskill.FrontMatter, len(b.matters))
	copy(out, b.matters)
	return out, nil
}

func (b *embeddedEinoBackend) Get(ctx context.Context, name string) (einoskill.Skill, error) {
	skill, ok := b.skills[name]
	if !ok {
		return einoskill.Skill{}, fmt.Errorf("skill not found: %s", name)
	}
	data := runtimeSkillTemplateDataFromContext(ctx)
	if len(data) == 0 {
		return skill, nil
	}
	rendered := skill
	rendered.Content = renderSkillTemplate(rendered.Content, data)
	rendered.Description = renderSkillTemplate(rendered.Description, data)
	return rendered, nil
}

func readEmbeddedReference(filePath string) (string, error) {
	raw, err := einoSkillFS.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func renderSkillTemplate(content string, data map[string]string) string {
	if strings.TrimSpace(content) == "" || len(data) == 0 {
		return content
	}
	rendered := content
	for key, value := range data {
		rendered = strings.ReplaceAll(rendered, "{{"+key+"}}", value)
	}
	return rendered
}

func parseEmbeddedFrontmatter(data string) (frontmatter string, content string, err error) {
	const delimiter = "---"

	trimmed := strings.TrimSpace(data)
	if !strings.HasPrefix(trimmed, delimiter) {
		return "", "", fmt.Errorf("file does not start with frontmatter delimiter")
	}

	rest := trimmed[len(delimiter):]
	endIdx := strings.Index(rest, "\n"+delimiter)
	if endIdx == -1 {
		return "", "", fmt.Errorf("frontmatter closing delimiter not found")
	}

	frontmatter = strings.TrimSpace(rest[:endIdx])
	content = strings.TrimSpace(rest[endIdx+len("\n"+delimiter):])
	return frontmatter, content, nil
}
