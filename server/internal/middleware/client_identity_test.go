package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestClientIdentityMiddlewareBlocksMissingUserAgent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := clientIdentityTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/agent/conversations", nil)
	req.Header.Set("User-Agent", "")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
	var body struct {
		ErrCode int         `json:"errcode"`
		ErrMsg  string      `json:"errmsg"`
		Data    interface{} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.ErrCode != 20003 || body.ErrMsg != "permission denied" || body.Data != nil {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestClientIdentityMiddlewareAllowsMatchingUserAgent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := clientIdentityTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/agent/conversations", nil)
	req.Header.Set("User-Agent", "1zTrip Flutter Android")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestClientIdentityMiddlewareMatchesCaseInsensitiveUserAgent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := clientIdentityTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/agent/conversations", nil)
	req.Header.Set("User-Agent", "1ztrip android")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestClientIdentityMiddlewareSkipsPublicRoutesAndOptions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := clientIdentityTestRouter()

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "health", method: http.MethodGet, path: "/health"},
		{name: "errcode", method: http.MethodGet, path: "/errcode"},
		{name: "swagger", method: http.MethodGet, path: "/swagger/index.html"},
		{name: "options", method: http.MethodOptions, path: "/agent/conversations"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("User-Agent", "")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
		})
	}
}

func TestClientIdentityMiddlewareCanBeDisabledWithEmptyEnv(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(ClientUserAgentTokenEnv, "")
	router := clientIdentityTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/agent/conversations", nil)
	req.Header.Set("User-Agent", "")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func clientIdentityTestRouter() *gin.Engine {
	router := gin.New()
	router.Use(ClientIdentityMiddleware())
	for _, path := range []string{"/agent/conversations", "/health", "/errcode", "/swagger/index.html"} {
		router.Handle(http.MethodGet, path, func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
	}
	router.Handle(http.MethodOptions, "/agent/conversations", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return router
}
