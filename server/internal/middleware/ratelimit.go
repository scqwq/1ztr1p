package middleware

import (
	"fmt"
	"log/slog"
	"time"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/gin-gonic/gin"
)

func UserRateLimitMiddleware(limiter database.RateLimiter, limit int, window time.Duration, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}

		raw, ok := c.Get(ContextUserIDKey)
		if !ok {
			c.Next()
			return
		}

		userID, ok := raw.(string)
		if !ok || userID == "" {
			c.Next()
			return
		}

		allowed, err := limiter.Allow(c.Request.Context(), fmt.Sprintf("user:%s", userID), limit, window)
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
