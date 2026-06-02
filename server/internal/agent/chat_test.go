package agent

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestStreamRecoversPanicAndClosesChannels(t *testing.T) {
	service := &EinoChatService{
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		streamRunner: func(context.Context, []*schema.Message, chan ChatChunk, chan error) {
			panic("stream exploded")
		},
	}

	stream := service.Stream(context.Background(), []*schema.Message{{Role: schema.User, Content: "hello"}})

	if chunk, ok := <-stream.Chunks; ok {
		t.Fatalf("unexpected chunk after panic: %#v", chunk)
	}

	err, ok := <-stream.Errors
	if !ok {
		t.Fatal("error channel closed without panic error")
	}
	if err == nil {
		t.Fatal("panic recovery error is nil")
	}
	if strings.Contains(err.Error(), "stream exploded") {
		t.Fatalf("panic detail leaked in error: %v", err)
	}
	if err.Error() != "agent stream failed" {
		t.Fatalf("error = %q, want agent stream failed", err.Error())
	}
	if _, ok := <-stream.Errors; ok {
		t.Fatal("error channel should close after panic error")
	}
}
