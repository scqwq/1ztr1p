package middleware

import (
	"log/slog"
	"net"
	"time"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/gin-gonic/gin"
)

func UserRateLimitMiddleware(limiter database.RateLimiter, limit int, window time.Duration, logger *slog.Logger) gin.HandlerFunc {
	return rateLimitMiddleware(limiter, limit, window, logger, func(c *gin.Context) string {
		if userID := c.GetString(ContextUserIDKey); userID != "" {
			return "user:" + userID
		}
		return ""
	})
}

func RegistrationRateLimitMiddleware(limiter database.RateLimiter, limit int, window time.Duration, logger *slog.Logger) gin.HandlerFunc {
	return rateLimitMiddleware(limiter, limit, window, logger, func(c *gin.Context) string {
		// Use the actual peer address. Forwarded headers are not trusted here.
		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err != nil || host == "" {
			return "registration:unknown"
		}
		return "registration:" + host
	})
}

func rateLimitMiddleware(limiter database.RateLimiter, limit int, window time.Duration, logger *slog.Logger, keyFor func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}

		key := keyFor(c)
		if key == "" {
			c.Next()
			return
		}

		allowed, err := limiter.Allow(c.Request.Context(), key, limit, window)
		if err != nil {
			if logger != nil {
				logger.Warn("rate_limit_check_failed", slog.Any("error", err))
			}
			c.Next()
			return
		}
		if !allowed {
			apiresponse.Abort(c, constants.CodeTooManyRequests)
			return
		}

		c.Next()
	}
}
