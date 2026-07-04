package tools

import (
	"context"
	"testing"
)

func TestBuildJSONOutputReturnsStrictJSON(t *testing.T) {
	result, err := BuildJSONOutput(context.Background(), JSONOutputParams{
		Role:    " assistant ",
		Message: " 你好，世界 ",
	})
	if err != nil {
		t.Fatalf("BuildJSONOutput() error = %v", err)
	}
	const want = `{"role":"assistant","message":"你好，世界"}`
	if result != want {
		t.Fatalf("BuildJSONOutput() = %q, want %q", result, want)
	}
}
