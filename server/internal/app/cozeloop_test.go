package app

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
)

func TestStartCozeLoopRequiresOptInAndCredentials(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cfg         config.CozeLoopConfig
		wantWarning bool
	}{
		{"disabled with credentials", config.CozeLoopConfig{WorkspaceID: "workspace", APIToken: "token"}, false},
		{"enabled without workspace", config.CozeLoopConfig{Enabled: true, APIToken: "token"}, true},
		{"enabled without token", config.CozeLoopConfig{Enabled: true, WorkspaceID: "workspace"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, nil))
			if client := startCozeLoop(tc.cfg, logger); client != nil {
				t.Fatal("CozeLoop client was started")
			}
			if warned := strings.Contains(logs.String(), "cozeloop_trace_incomplete_config"); warned != tc.wantWarning {
				t.Fatalf("unexpected CozeLoop startup log: %s", logs.String())
			}
		})
	}
}
