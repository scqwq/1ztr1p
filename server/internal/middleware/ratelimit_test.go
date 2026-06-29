package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/gin-gonic/gin"
)

type fakeRateLimiter struct {
	allowed bool
	err     error
	calls   int
}

func (f *fakeRateLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	f.calls++
	return f.allowed, f.err
}

func TestUserRateLimitMiddlewareBlocksWhenLimitExceeded(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := &fakeRateLimiter{allowed: false}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "42")
		c.Next()
	})
	router.Use(UserRateLimitMiddleware(limiter, 10, time.Minute, nil))
	router.GET("/limited", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
	if limiter.calls != 1 {
		t.Fatalf("limiter calls = %d, want 1", limiter.calls)
	}
	if body := rec.Body.String(); body == "" {
		t.Fatal("expected error body")
	}
	if constants.ErrCodeHTTPStatus(constants.CodeTooManyRequests) != http.StatusTooManyRequests {
		t.Fatal("unexpected too many requests status mapping")
	}
}

func TestUserRateLimitMiddlewareAllowsWhenLimiterUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var limiter database.RateLimiter
	router := gin.New()
	router.Use(UserRateLimitMiddleware(limiter, 10, time.Minute, nil))
	router.GET("/limited", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
