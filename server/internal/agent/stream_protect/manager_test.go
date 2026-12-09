package stream_protect

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
)

func TestManagerResumeReplaysBufferedAndLiveChunks(t *testing.T) {
	manager := NewManager()
	manager.newID = func() string { return "stream-1" }

	release := make(chan struct{})
	sub, err := manager.Start(context.Background(), StartInput{UserID: 7}, func(context.Context) agent.ChatStream {
		chunks := make(chan agent.ChatChunk, 2)
		errs := make(chan error)
		go func() {
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "hello"}
			<-release
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: " world"}
			close(chunks)
			close(errs)
		}()
		return agent.ChatStream{Chunks: chunks, Errors: errs}
	}, nil)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	first := expectEvent(t, sub.Events)
	if first.Offset != 0 || first.Chunk.Content != "hello" {
		t.Fatalf("first event = %+v", first)
	}

	resumed, err := manager.Resume("stream-1", 7, 1)
	if err != nil {
		t.Fatalf("Resume() error = %v", err)
	}

	close(release)

	second := expectEvent(t, resumed.Events)
	if second.Offset != 1 || second.Chunk.Content != " world" {
		t.Fatalf("second event = %+v", second)
	}
	done := expectEvent(t, resumed.Events)
	if !done.Done || done.Err != nil {
		t.Fatalf("done event = %+v", done)
	}
}

func TestManagerResumeReturnsTerminalError(t *testing.T) {
	manager := NewManager()
	manager.newID = func() string { return "stream-err" }
	upstreamErr := errors.New("upstream failed")

	_, err := manager.Start(context.Background(), StartInput{UserID: 9}, func(context.Context) agent.ChatStream {
		chunks := make(chan agent.ChatChunk)
		errs := make(chan error, 1)
		errs <- upstreamErr
		close(errs)
		return agent.ChatStream{Chunks: chunks, Errors: errs}
	}, nil)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	resumed, err := manager.Resume("stream-err", 9, 0)
	if err != nil {
		t.Fatalf("Resume() error = %v", err)
	}

	event := expectEvent(t, resumed.Events)
	if !errors.Is(event.Err, upstreamErr) {
		t.Fatalf("event.Err = %v, want %v", event.Err, upstreamErr)
	}
}

func TestManagerResumeRejectsWrongUserAndOffset(t *testing.T) {
	manager := NewManager()
	manager.newID = func() string { return "stream-2" }

	_, err := manager.Start(context.Background(), StartInput{UserID: 3}, func(context.Context) agent.ChatStream {
		chunks := make(chan agent.ChatChunk)
		errs := make(chan error)
		close(chunks)
		close(errs)
		return agent.ChatStream{Chunks: chunks, Errors: errs}
	}, nil)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	if _, err := manager.Resume("stream-2", 4, 0); !errors.Is(err, ErrStreamAccessDenied) {
		t.Fatalf("Resume() error = %v, want access denied", err)
	}
	if _, err := manager.Resume("stream-2", 3, 1); !errors.Is(err, ErrInvalidStreamOffset) {
		t.Fatalf("Resume() error = %v, want invalid offset", err)
	}
}

func TestManagerStopByOwnerCancelsProducer(t *testing.T) {
	manager := NewManager()
	sub, err := manager.Start(context.Background(), StartInput{UserID: 7}, func(ctx context.Context) agent.ChatStream {
		chunks := make(chan agent.ChatChunk)
		go func() {
			<-ctx.Done()
			close(chunks)
		}()
		return agent.ChatStream{Chunks: chunks}
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Stop(sub.StreamID, 8); !errors.Is(err, ErrStreamAccessDenied) {
		t.Fatalf("Stop() for another account = %v", err)
	}
	if err := manager.Stop(sub.StreamID, 7); err != nil {
		t.Fatal(err)
	}
	event := expectEvent(t, sub.Events)
	if event.Done || !errors.Is(event.Err, context.Canceled) {
		t.Fatalf("terminal event = %+v, want cancellation", event)
	}
}

func expectEvent(t *testing.T, events <-chan Event) Event {
	t.Helper()

	select {
	case event, ok := <-events:
		if !ok {
			t.Fatal("events channel closed early")
		}
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event")
		return Event{}
	}
}
