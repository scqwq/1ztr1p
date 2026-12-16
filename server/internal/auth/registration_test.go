package auth

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestInviteExpiresAndIsUsedOnlyAfterSuccessfulRegistration(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.SiteOwner{}, &model.RegistrationInvite{})
	ctx := context.Background()
	owner := createInvitationOwner(t, db)
	now := time.Now().UTC()
	svc := NewService(db, config.AuthConfig{JWTSecret: "invite-test", JWTExpiresHours: 1})
	svc.now = func() time.Time { return now }

	if _, err := svc.Register(ctx, registration("public-closed", "pass")); !errors.Is(err, ErrPublicRegistrationDisabled) {
		t.Fatalf("ordinary registration disabled: %v", err)
	}
	if _, err := svc.IssueInvite(ctx, owner+1); !errors.Is(err, ErrOwnerRequired) {
		t.Fatalf("ordinary account issued invite: %v", err)
	}
	invite, err := svc.IssueInvite(ctx, owner)
	if err != nil || !invite.ExpiresAt.Equal(now.Add(6*time.Hour)) {
		t.Fatalf("issue invitation: expiration %v, error %v", invite.ExpiresAt, err)
	}
	var row model.RegistrationInvite
	if err := db.First(&row, "digest = ?", inviteDigest(invite.Code)).Error; err != nil || row.Digest == invite.Code {
		t.Fatal("expected only the invite digest to be stored")
	}

	req := model.InviteRegistrationRequest{
		RegistrationRequest: registration("invite-owner", "test-password"),
		InviteCode:          invite.Code,
	}
	now = now.Add(time.Hour)
	if _, err := svc.RegisterWithInvite(ctx, req); !errors.Is(err, ErrDuplicateUsername) {
		t.Fatalf("using duplicate username: %v", err)
	}
	req.Username = "invited-user"
	req.ConfirmPassword = "mismatch"
	if _, err := svc.RegisterWithInvite(ctx, req); !errors.Is(err, ErrPasswordMismatch) {
		t.Fatalf("using mismatched confirmation: %v", err)
	}
	req.ConfirmPassword = req.Password
	resp, err := svc.RegisterWithInvite(ctx, req)
	if err != nil || resp.Token == "" || resp.User.Username != req.Username {
		t.Fatalf("valid registration after failed attempts: %v", err)
	}
	if err := db.First(&row, "digest = ?", inviteDigest(invite.Code)).Error; err != nil ||
		row.UsedAt == nil || row.UsedBy == nil || *row.UsedBy != resp.User.ID {
		t.Fatalf("invite consumption was not recorded: %v", err)
	}
	req.Username = "reused-code-user"
	if _, err := svc.RegisterWithInvite(ctx, req); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("used code was accepted: %v", err)
	}
	expiring, err := svc.IssueInvite(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	now = expiring.ExpiresAt
	req.InviteCode = expiring.Code
	if _, err := svc.RegisterWithInvite(ctx, req); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("expiration boundary: %v", err)
	}
}

func TestConcurrentInviteRedemptionCreatesOneAccount(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated TEST_POSTGRES_DSN")
	}
	pg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	adminPool := stdlib.OpenDB(*pg)
	defer adminPool.Close()
	// Separate sessions must see committed setup rows, so this test owns a new schema.
	schema := "invite_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := adminPool.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := adminPool.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	pg.RuntimeParams["search_path"] = schema
	pool := stdlib.OpenDB(*pg)
	defer pool.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.SiteOwner{}, &model.RegistrationInvite{}); err != nil {
		t.Fatal(err)
	}
	owner := createInvitationOwner(t, db)
	svc := NewService(db, config.AuthConfig{JWTSecret: "invite-test", JWTExpiresHours: 1})
	invite, err := svc.IssueInvite(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}

	names := []string{"concurrent-user-a", "concurrent-user-b"}
	start := make(chan struct{})
	results := make(chan error, len(names))
	var ready sync.WaitGroup
	for _, name := range names {
		ready.Add(1)
		go func() {
			ready.Done()
			<-start
			_, err := svc.RegisterWithInvite(ctx, model.InviteRegistrationRequest{
				RegistrationRequest: registration(name, "test-password"),
				InviteCode:          invite.Code,
			})
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	var successful int
	for range names {
		if err := <-results; err == nil {
			successful++
		} else if !errors.Is(err, ErrInvalidInvite) {
			t.Fatal(err)
		}
	}
	var persisted int64
	err = db.Model(&model.User{}).Where("username IN ?", names).Count(&persisted).Error
	if err != nil || successful != 1 || persisted != 1 {
		t.Fatalf("successful %d, persisted %d, error %v", successful, persisted, err)
	}
}

func createInvitationOwner(t *testing.T, db *gorm.DB) uint {
	t.Helper()
	user := model.User{Username: "invite-owner", PasswordHash: "unused"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	site := model.SiteOwner{ID: 1}
	if err := db.FirstOrCreate(&site, model.SiteOwner{ID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&site).Update("user_id", user.ID).Error; err != nil {
		t.Fatal(err)
	}
	return user.ID
}
