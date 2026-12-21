package usermodel

import (
	"strings"
	"testing"
)

func TestNewStoreReportsEncryptionKeyConfigurationErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		secret string
		want   string
	}{
		{name: "missing", want: "MODEL_CONFIG_ENCRYPTION_KEY is missing"},
		{name: "whitespace", secret: " \t", want: "MODEL_CONFIG_ENCRYPTION_KEY is missing"},
		{name: "too short", secret: "00", want: "must contain 64 hexadecimal characters"},
		{name: "not hexadecimal", secret: strings.Repeat("z", 64), want: "must contain 64 hexadecimal characters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewStore(nil, tc.secret)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewStore() error = %v, want error containing %q", err, tc.want)
			}
		})
	}
}
