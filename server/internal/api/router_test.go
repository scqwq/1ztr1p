package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

const routerTestUserAgent = "1zTrip Router Test"

type routerFakeChatService struct{}

func (routerFakeChatService) Chat(context.Context, []*schema.Message) (agent.ChatResult, error) {
	return agent.ChatResult{Content: "route ok"}, nil
}

func (routerFakeChatService) Stream(context.Context, []*schema.Message) agent.ChatStream {
	chunks := make(chan agent.ChatChunk)
	errs := make(chan error)
	close(chunks)
	close(errs)
	return agent.ChatStream{Chunks: chunks, Errors: errs}
}

func (routerFakeChatService) Close() error {
	return nil
}

func (routerFakeChatService) Prepare(_ context.Context, messages []*schema.Message) ([]*schema.Message, *agentmemory.Session, error) {
	return messages, nil, nil
}

func TestWebAssetsShareServerWithAPI(t *testing.T) {
	t.Setenv(middleware.ClientUserAgentTokenEnv, middleware.DefaultClientUserAgentToken)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := NewRouter(routerFakeChatService{}, nil, logger, nil, nil, nil)

	for _, test := range []struct {
		path string
		code int
		body string
	}{
		{"/web/", http.StatusOK, "<title>简旅"},
		{"/web/app.js", http.StatusOK, "location.origin"},
		{"/web/chat.js", http.StatusOK, "stream_resume_id"},
		{"/web/style.css", http.StatusOK, ":root"},
		{"/web/images/west_lake_hangzhou.jpg", http.StatusOK, ""},
		{"/web/.env", http.StatusNotFound, ""},
		{"/health", http.StatusOK, `"status":"ok"`},
	} {
		t.Run(test.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.path, nil))
			if rec.Code != test.code {
				t.Fatalf("status = %d, want %d", rec.Code, test.code)
			}
			if !strings.Contains(rec.Body.String(), test.body) {
				t.Fatalf("response does not contain %q", test.body)
			}
		})
	}
}

func TestWebClientCanReachAuthAndChat(t *testing.T) {
	t.Setenv(middleware.ClientUserAgentTokenEnv, middleware.DefaultClientUserAgentToken)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := NewRouter(routerFakeChatService{}, auth.NewService(nil, config.AuthConfig{}), logger, nil, nil, nil)

	for _, test := range []struct {
		method string
		path   string
		code   int
	}{
		{http.MethodPost, "/auth/login", http.StatusBadRequest},
		{http.MethodPost, "/auth/register", http.StatusBadRequest},
		{http.MethodPost, "/auth/register/invite", http.StatusBadRequest},
		{http.MethodGet, "/auth/registration", http.StatusOK},
		{http.MethodPost, "/agent/v1/chat/completions", http.StatusUnauthorized},
		{http.MethodGet, "/agent/conversations", http.StatusUnauthorized},
		{http.MethodPost, "/agent/journeys/search", http.StatusUnauthorized},
		{http.MethodPost, "/agent/journeys/search/page", http.StatusUnauthorized},
		{http.MethodPost, "/agent/journeys/search/unknown", http.StatusForbidden},
		{http.MethodGet, "/agent/workspaces/new", http.StatusUnauthorized},
		{http.MethodPut, "/agent/workspaces/new", http.StatusUnauthorized},
		{http.MethodPost, "/agent/workspaces/new/assist", http.StatusUnauthorized},
		{http.MethodPost, "/agent/workspaces/new/confirm", http.StatusUnauthorized},
		{http.MethodPost, "/agent/workspaces/new/cancel", http.StatusUnauthorized},
		{http.MethodGet, "/auth/session", http.StatusUnauthorized},
		{http.MethodOptions, "/auth/login", http.StatusNoContent},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(middleware.WebClientHeader, "1zTrip Web")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != test.code {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, test.code, rec.Body.String())
			}
			if test.method == http.MethodOptions && !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), middleware.WebClientHeader) {
				t.Fatal("CORS response does not allow the Web client header")
			}
		})
	}
}

type webJourneyService struct {
	routerFakeChatService
	calls int
}

func (s *webJourneyService) JourneyProvider() journey.Provider { return s }
func (*webJourneyService) Simulated() bool                     { return true }
func (s *webJourneyService) Search(_ context.Context, q journey.QuoteQuery) ([]journey.Leg, error) {
	s.calls++
	var legs []journey.Leg
	for _, mode := range []journey.Transport{journey.Rail, journey.Flight} {
		legs = append(legs, journey.Leg{
			ID: string(mode), Mode: mode, FareFen: 100,
			From: journey.Terminal{ID: "A", City: q.Origin.ID}, To: journey.Terminal{ID: "B", City: q.Destination.ID},
			Departs: q.Date.Add(time.Hour), Arrives: q.Date.Add(2 * time.Hour),
		})
	}
	return legs, nil
}

func TestWebJourneyCategorySwitch(t *testing.T) {
	t.Setenv(middleware.ClientUserAgentTokenEnv, middleware.DefaultClientUserAgentToken)
	const secret = "test-only-web-journey"
	svc := &webJourneyService{}
	router := NewRouter(svc, auth.NewService(nil, config.AuthConfig{JWTSecret: secret}), slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)
	post := func(path, user, origin string, body any, want int) []byte {
		t.Helper()
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "https://example.test"+path, strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		req.Header.Set(middleware.WebClientHeader, "1zTrip Web")
		req.Header.Set("Origin", origin)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{Subject: user}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: middleware.WebSessionCookie, Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("POST %s returned %d, want %d: %s", path, rec.Code, want, rec.Body)
		}
		return rec.Body.Bytes()
	}
	const origin = "https://example.test"
	const search = "/agent/journeys/search"
	req := journey.Request{Mode: journey.ModeDirect, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-02-01"}}
	var result struct{ Data journey.Result }
	if err := json.Unmarshal(post(search, "7", origin, req, http.StatusOK), &result); err != nil {
		t.Fatal(err)
	}
	page := journey.PageRequest{Snapshot: result.Data.Snapshot, Category: "rail", Page: 1}
	for _, category := range []string{"rail", "flight", "rail"} {
		page.Category = category
		var response struct{ Data journey.Page }
		if err := json.Unmarshal(post(search+"/page", "7", origin, page, http.StatusOK), &response); err != nil {
			t.Fatal(err)
		}
		p := response.Data
		if p.Category != category || p.Page != 1 || p.Total != 1 || len(p.Options) != 1 || len(p.Options[0].Legs) != 1 || string(p.Options[0].Legs[0].Mode) != category {
			t.Fatalf("unexpected %s page: %+v", category, p)
		}
	}
	post(search+"/page", "8", origin, page, http.StatusBadRequest)
	post(search+"/page", "7", "https://other.test", page, http.StatusForbidden)
	if svc.calls != 1 {
		t.Fatalf("switching categories made %d provider calls, want 1", svc.calls)
	}
}

func TestChatCompletionRoutesShareAuthenticatedHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authService := newRouterTestAuthService(t)
	token := registerRouterTestUser(t, authService)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

	for _, path := range []string{"/v1/chat/completions", "/agent/v1/chat/completions"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"messages":[{"role":"user","content":"hello"}]}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("User-Agent", routerTestUserAgent)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"content":"route ok"`) {
				t.Fatalf("body missing chat content:\n%s", rec.Body.String())
			}
		})
	}

	req := httptest.NewRequest(http.MethodPost, "/agent/v1/chat/completions/json", strings.NewReader(`{"messages":[{"role":"user","content":"hello"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", routerTestUserAgent)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("json route status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `\"role\":\"assistant\"`) {
		t.Fatalf("json route body missing wrapped content:\n%s", rec.Body.String())
	}
}

func TestErrCodeRouteReturnsCatalog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/errcode", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		ErrCode int `json:"errcode"`
		Data    struct {
			Version    string `json:"version"`
			Total      int    `json:"total"`
			Categories []struct {
				Name     string `json:"name"`
				ErrCodes []struct {
					ErrCode int `json:"errcode"`
				} `json:"errcodes"`
			} `json:"categories"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.ErrCode != 0 {
		t.Fatalf("errcode = %d, want 0; body = %s", body.ErrCode, rec.Body.String())
	}
	if body.Data.Version != "1.0.0" || body.Data.Total != 41 {
		t.Fatalf("unexpected catalog metadata: %+v", body.Data)
	}
	if len(body.Data.Categories) == 0 || body.Data.Categories[0].ErrCodes[0].ErrCode != 0 {
		t.Fatalf("catalog is missing success errcode: %+v", body.Data.Categories)
	}
}

func TestSwaggerUIAvailabilityFollowsMode(t *testing.T) {
	t.Setenv(gin.EnvGinMode, "")
	mode := gin.Mode()
	t.Cleanup(func() { gin.SetMode(mode) })
	t.Setenv("ENABLE_SWAGGER", "")
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})

	t.Run("debug mode exposes swagger", func(t *testing.T) {
		gin.SetMode(gin.DebugMode)
		router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("release mode hides swagger by default", func(t *testing.T) {
		gin.SetMode(gin.ReleaseMode)
		router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("release mode exposes swagger when enabled", func(t *testing.T) {
		t.Setenv("ENABLE_SWAGGER", "true")
		gin.SetMode(gin.ReleaseMode)
		router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func TestPublicRoutesAreDocumentedInSwagger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("ENABLE_SWAGGER", "true")
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

	spec := readSwaggerSpec(t)
	for _, route := range router.Routes() {
		if strings.HasPrefix(route.Path, "/swagger/") || strings.HasPrefix(route.Path, "/web/") {
			continue
		}
		docPath := ginPathToSwaggerPath(route.Path)
		methods, ok := spec.Paths[docPath]
		if !ok {
			t.Fatalf("route %s %s is missing from swagger paths", route.Method, route.Path)
		}
		if _, ok := methods[strings.ToLower(route.Method)]; !ok {
			t.Fatalf("route %s %s is missing from swagger path %s", route.Method, route.Path, docPath)
		}
	}
}

type swaggerSpec struct {
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

func readSwaggerSpec(t *testing.T) swaggerSpec {
	t.Helper()

	data, err := os.ReadFile("../../docs/swagger/swagger.json")
	if err != nil {
		t.Fatalf("read swagger spec: %v", err)
	}
	var spec swaggerSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatalf("parse swagger spec: %v", err)
	}
	if len(spec.Paths) == 0 {
		t.Fatal("swagger spec contains no paths")
	}
	return spec
}

func ginPathToSwaggerPath(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[i] = "{" + strings.TrimPrefix(part, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}

func TestChatCompletionRoutesRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

	for _, path := range []string{"/v1/chat/completions", "/agent/v1/chat/completions", "/agent/v1/chat/completions/json"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"messages":[{"role":"user","content":"hello"}]}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", routerTestUserAgent)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			var body struct {
				ErrCode int `json:"errcode"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not JSON: %v", err)
			}
			if body.ErrCode != 20000 {
				t.Fatalf("errcode = %d, want %d; body = %s", body.ErrCode, 20000, rec.Body.String())
			}
		})
	}
}

func TestChatCompletionRoutesRejectInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"messages":[{"role":"user","content":"hello"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer invalid-token")
	req.Header.Set("User-Agent", routerTestUserAgent)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	var body struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.ErrCode != 20001 {
		t.Fatalf("errcode = %d, want %d; body = %s", body.ErrCode, 20001, rec.Body.String())
	}
}

func TestRouterRecoversHandlerPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authService := newRouterTestAuthService(t)
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})
	router := NewRouter(routerFakeChatService{}, authService, slog.New(slog.NewTextHandler(io.Discard, nil)), db, nil, nil)
	router.GET("/panic", func(*gin.Context) {
		panic("handler exploded")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("User-Agent", routerTestUserAgent)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	var body struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.ErrCode != 50000 {
		t.Fatalf("errcode = %d, want %d; body = %s", body.ErrCode, 50000, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "handler exploded") {
		t.Fatalf("panic detail leaked in response: %s", rec.Body.String())
	}
}

func newRouterTestAuthService(t *testing.T) *auth.Service {
	t.Helper()

	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.Message{}, &model.AsyncPlanTask{})

	return auth.NewService(db, config.AuthConfig{
		JWTSecret:                 "test-secret",
		JWTExpiresHours:           1,
		PublicRegistrationEnabled: true,
	})
}

func registerRouterTestUser(t *testing.T, authService *auth.Service) string {
	t.Helper()

	resp, err := authService.Register(context.Background(), model.RegistrationRequest{
		Username:        "route-user-" + strings.NewReplacer("/", "-", " ", "-").Replace(t.Name()),
		Password:        "password123",
		ConfirmPassword: "password123",
	})
	if err != nil {
		t.Fatalf("register test user: %v", err)
	}
	return resp.Token
}
