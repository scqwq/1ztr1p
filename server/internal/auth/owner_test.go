package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
)

func TestOwnerTransferAndAccountRestoration(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.SiteOwner{})
	if err := db.FirstOrCreate(&model.SiteOwner{ID: 1}, model.SiteOwner{ID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.SiteOwner{ID: 1}).Update("user_id", nil).Error; err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	svc := NewService(db, config.AuthConfig{JWTSecret: "owner-test", JWTExpiresHours: 1, PublicRegistrationEnabled: true})
	first, err := svc.Register(ctx, registration("owner-test-a", "test-password"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Register(ctx, registration("owner-test-b", "test-password"))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetOwner(ctx, first.User.Username, false); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetOwner(ctx, second.User.Username, false); !errors.Is(err, ErrOwnerExists) {
		t.Fatalf("grant with existing owner: %v", err)
	}
	if err := svc.SetBanned(ctx, second.User.ID, first.User.ID, true); !errors.Is(err, ErrOwnerRequired) {
		t.Fatalf("moderation by ordinary account: %v", err)
	}
	if err := svc.SetBanned(ctx, first.User.ID, first.User.ID, true); !errors.Is(err, ErrOwnerProtected) {
		t.Fatalf("owner ban: %v", err)
	}
	if err := svc.SetBanned(ctx, first.User.ID, second.User.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateToken(second.Token); err == nil {
		t.Fatal("banned account still has a valid token")
	}
	if _, err := svc.Login(second.User.Username, "test-password"); !errors.Is(err, ErrBanned) {
		t.Fatalf("banned account could log in: %v", err)
	}
	if err := svc.SetOwner(ctx, second.User.Username, true); !errors.Is(err, ErrTargetBanned) {
		t.Fatalf("transfer to banned account: %v", err)
	}
	if err := svc.SetBanned(ctx, first.User.ID, second.User.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateToken(second.Token); err == nil {
		t.Fatal("restoring the account also restored its old token")
	}
	if _, err := svc.Login(second.User.Username, "test-password"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetOwner(ctx, second.User.Username, true); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetBanned(ctx, first.User.ID, second.User.ID, true); !errors.Is(err, ErrOwnerRequired) {
		t.Fatalf("previous owner still has permission: %v", err)
	}
}
