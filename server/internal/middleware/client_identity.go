package middleware

import (
	"os"
	"strings"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/gin-gonic/gin"
)

const (
	DefaultClientUserAgentToken = "1zTrip"
	ClientUserAgentTokenEnv     = "CLIENT_USER_AGENT_TOKEN"
)

func ClientIdentityMiddleware() gin.HandlerFunc {
	requiredToken := clientUserAgentToken()
	lowerRequiredToken := strings.ToLower(requiredToken)

	return func(c *gin.Context) {
		if requiredToken == "" || shouldSkipClientIdentity(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}

		userAgent := strings.ToLower(c.Request.UserAgent())
		if !strings.Contains(userAgent, lowerRequiredToken) {
			apiresponse.Abort(c, constants.CodePermissionDenied)
			return
		}

		c.Next()
	}
}

func clientUserAgentToken() string {
	value, ok := os.LookupEnv(ClientUserAgentTokenEnv)
	if !ok {
		return DefaultClientUserAgentToken
	}
	return strings.TrimSpace(value)
}

func shouldSkipClientIdentity(method, path string) bool {
	if method == "OPTIONS" {
		return true
	}
	switch {
	case path == "/health", path == "/errcode":
		return true
	case strings.HasPrefix(path, "/swagger/"):
		return true
	default:
		return false
	}
}
