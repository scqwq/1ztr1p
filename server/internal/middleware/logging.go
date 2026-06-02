package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery
		if rawQuery != "" {
			path += "?" + rawQuery
		}

		c.Next()

		attrs := []slog.Attr{
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.Int("status", c.Writer.Status()),
			slog.Float64("latency_ms", float64(time.Since(start).Microseconds())/1000),
			slog.String("client_ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, slog.String("error", c.Errors.String()))
		}

		logger.LogAttrs(c.Request.Context(), levelForStatus(c.Writer.Status()), "http_request", attrs...)
	}
}

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.ErrorContext(c.Request.Context(), "panic_recovered",
					slog.Any("error", recovered),
					slog.String("method", c.Request.Method),
					slog.String("path", c.Request.URL.RequestURI()),
					slog.String("client_ip", c.ClientIP()),
					slog.String("stack", string(debug.Stack())),
				)
				apiresponse.Abort(c, constants.CodeInternalServerError)
			}
		}()

		c.Next()
	}
}

func levelForStatus(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
