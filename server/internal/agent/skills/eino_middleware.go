package skill

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	einoskill "github.com/cloudwego/eino/adk/middlewares/skill"
)

// NewEinoMiddleware creates the official Eino skill middleware backed by this package's skill docs.
func NewEinoMiddleware(ctx context.Context) (adk.ChatModelAgentMiddleware, error) {
	backend, err := NewEinoBackend()
	if err != nil {
		return nil, fmt.Errorf("create eino skill backend: %w", err)
	}

	handler, err := einoskill.NewMiddleware(ctx, &einoskill.Config{
		Backend:      backend,
		BuildContent: buildEmbeddedSkillResult,
	})
	if err != nil {
		return nil, fmt.Errorf("create eino skill middleware: %w", err)
	}
	return handler, nil
}
