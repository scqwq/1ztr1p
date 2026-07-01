package skill

import (
	"context"
	"testing"
)

func TestEmbeddedEinoBackendListAndGet(t *testing.T) {
	backend, err := NewEinoBackend()
	if err != nil {
		t.Fatalf("NewEinoBackend() error = %v", err)
	}

	matters, err := backend.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(matters) < 8 {
		t.Fatalf("List() len = %d, want at least 8", len(matters))
	}

	skill, err := backend.Get(context.Background(), "travel-trip-planning")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if skill.Name != "travel-trip-planning" {
		t.Fatalf("skill.Name = %s, want travel-trip-planning", skill.Name)
	}
	if skill.Content == "" {
		t.Fatal("skill.Content is empty")
	}
}
