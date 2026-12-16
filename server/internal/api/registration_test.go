package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
)

func TestInviteRegistrationInInviteOnlyMode(t *testing.T) {
	t.Setenv(middleware.ClientUserAgentTokenEnv, middleware.DefaultClientUserAgentToken)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.SiteOwner{}, &model.RegistrationInvite{}, &model.AsyncPlanTask{})
	ctx := context.Background()
	if err := db.FirstOrCreate(&model.SiteOwner{ID: 1}, model.SiteOwner{ID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.SiteOwner{ID: 1}).Update("user_id", nil).Error; err != nil {
		t.Fatal(err)
	}

	cfg := config.AuthConfig{JWTSecret: "invitation-route-test", JWTExpiresHours: 1, PublicRegistrationEnabled: true}
	bootstrap := auth.NewService(db, cfg)
	owner, err := bootstrap.Register(ctx, model.RegistrationRequest{
		Username: "route-invite-owner", Password: "fixture-password", ConfirmPassword: "fixture-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	member, err := bootstrap.Register(ctx, model.RegistrationRequest{
		Username: "route-invite-member", Password: "fixture-password", ConfirmPassword: "fixture-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bootstrap.SetOwner(ctx, owner.User.Username, false); err != nil {
		t.Fatal(err)
	}

	cfg.PublicRegistrationEnabled = false
	svc := auth.NewService(db, cfg)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := NewRouter(routerFakeChatService{}, svc, logger, db, nil, nil)
	RegisterAccountRoutes(router, svc, nil, nil, logger)
	request := func(method, path string, payload any, bearer string, cookieMode bool, expected int) *httptest.ResponseRecorder {
		t.Helper()
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "https://trip.test:18080"+path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(middleware.WebClientHeader, "1zTrip Web")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if cookieMode {
			req.Header.Set(middleware.WebSessionHeader, "cookie")
			req.Header.Set("Origin", "https://trip.test:18080")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != expected {
			t.Fatalf("%s %s returned %d, want %d: %s", method, path, rec.Code, expected, rec.Body.String())
		}
		return rec
	}

	options := request(http.MethodGet, "/auth/registration", nil, "", false, http.StatusOK)
	var registration struct {
		Data model.RegistrationSettings `json:"data"`
	}
	if err := json.Unmarshal(options.Body.Bytes(), &registration); err != nil || registration.Data.PublicRegistrationEnabled {
		t.Fatalf("unexpected registration settings: %v", err)
	}

	req := model.RegistrationRequest{
		Username: "route-invite-new", Password: "fixture-password", ConfirmPassword: "fixture-password",
	}
	request(http.MethodPost, "/auth/register", req, "", true, http.StatusForbidden)
	request(http.MethodPost, "/admin/invites", nil, member.Token, false, http.StatusForbidden)
	out := request(http.MethodPost, "/admin/invites", nil, owner.Token, false, http.StatusCreated)
	var issued struct {
		Data model.IssuedInvite `json:"data"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &issued); err != nil || issued.Data.Code == "" {
		t.Fatalf("invalid invitation response: %v", err)
	}

	invited := model.InviteRegistrationRequest{RegistrationRequest: req, InviteCode: issued.Data.Code}
	invited.ConfirmPassword = "mismatch"
	request(http.MethodPost, "/auth/register/invite", invited, "", true, http.StatusBadRequest)
	invited.ConfirmPassword = invited.Password
	registered := request(http.MethodPost, "/auth/register/invite", invited, "", true, http.StatusCreated)
	cookies := registered.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != middleware.WebSessionCookie || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("expected a secure HttpOnly session cookie")
	}
	invited.Username += "-second"
	request(http.MethodPost, "/auth/register/invite", invited, "", false, http.StatusBadRequest)
}
