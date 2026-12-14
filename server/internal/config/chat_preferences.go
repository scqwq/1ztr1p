package config

import "context"

type ChatPreferences struct {
	WebMarkdown      bool
	JSONOutput       bool
	Model            string
	Jev              *bool
	SkipHistoryWrite bool
}

type chatPreferencesKey struct{}

func WithChatPreferences(ctx context.Context, prefs ChatPreferences) context.Context {
	return context.WithValue(ctx, chatPreferencesKey{}, prefs)
}

func ChatPreferencesFrom(ctx context.Context) ChatPreferences {
	prefs, _ := ctx.Value(chatPreferencesKey{}).(ChatPreferences)
	return prefs
}
