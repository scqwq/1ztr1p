package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
)

func newTestService(t *testing.T) *Service {
	t.Helper()

	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{})

	return NewService(db, config.AuthConfig{
		JWTSecret:                 "test-secret",
		JWTExpiresHours:           1,
		PublicRegistrationEnabled: true,
	})
}

func TestRegisterCreatesUserAndToken(t *testing.T) {
	service := newTestService(t)

	resp, err := service.Register(context.Background(), registration("alice", "password123"))
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if resp.Token == "" {
		t.Fatal("Register() token is empty")
	}
	if resp.User.ID == 0 {
		t.Fatal("Register() user ID is empty")
	}
	if resp.User.Username != "alice" {
		t.Fatalf("Register() username = %q, want alice", resp.User.Username)
	}
}

func TestRegisterRejectsDuplicateUsername(t *testing.T) {
	service := newTestService(t)

	if _, err := service.Register(context.Background(), registration("alice", "password123")); err != nil {
		t.Fatalf("first Register() error = %v", err)
	}
	_, err := service.Register(context.Background(), registration("alice", "password123"))
	if !errors.Is(err, ErrDuplicateUsername) {
		t.Fatalf("second Register() error = %v, want ErrDuplicateUsername", err)
	}
}

func TestLoginReturnsToken(t *testing.T) {
	service := newTestService(t)

	if _, err := service.Register(context.Background(), registration("alice", "password123")); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	resp, err := service.Login("alice", "password123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if resp.Token == "" {
		t.Fatal("Login() token is empty")
	}
	if resp.User.Username != "alice" {
		t.Fatalf("Login() username = %q, want alice", resp.User.Username)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	service := newTestService(t)

	if _, err := service.Register(context.Background(), registration("alice", "password123")); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	_, err := service.Login("alice", "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func registration(username, password string) model.RegistrationRequest {
	return model.RegistrationRequest{Username: username, Password: password, ConfirmPassword: password}
}
