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
	WebClientHeader             = "X-1zTrip-Client"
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
		if isWebClientEndpoint(c.Request.Method, c.Request.URL.Path) {
			webClient := strings.ToLower(c.GetHeader(WebClientHeader))
			if strings.Contains(webClient, lowerRequiredToken) {
				c.Next()
				return
			}
		}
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
	case path == "/health", path == "/errcode", path == "/app/journey-cities":
		return true
	case strings.HasPrefix(path, "/swagger/"), path == "/web", strings.HasPrefix(path, "/web/"):
		return true
	default:
		return false
	}
}

func isWebClientEndpoint(method, path string) bool {
	switch path {
	case "/auth/session", "/auth/registration":
		return method == "GET"
	case "/account/model":
		return method == "GET" || method == "PUT" || method == "DELETE"
	case "/account/model/test":
		return method == "POST"
	case "/admin/users":
		return method == "GET"
	case "/auth/login", "/auth/register", "/auth/register/invite", "/auth/logout", "/admin/invites", "/agent/v1/chat/completions", "/agent/v1/chat/stop", "/agent/trips/async", "/agent/tickets/async":
		return method == "POST"
	case "/agent/conversations", "/async/tasks", "/agent/v1/chat/options":
		return method == "GET"
	case "/agent/journeys":
		return method == "GET" || method == "POST"
	case "/agent/journeys/search", "/agent/journeys/search/page":
		return method == "POST"
	}
	if id, ok := strings.CutPrefix(path, "/admin/users/"); ok {
		return id != "" && !strings.Contains(id, "/") && method == "PATCH"
	}
	if rest, ok := strings.CutPrefix(path, "/agent/workspaces/"); ok {
		id, action, nested := strings.Cut(rest, "/")
		if id == "" {
			return false
		}
		if !nested {
			return method == "GET" || method == "PUT"
		}
		return method == "POST" && (action == "assist" || action == "confirm" || action == "cancel")
	}
	if strings.HasPrefix(path, "/agent/journeys/") {
		return method == "PUT"
	}
	return strings.HasPrefix(path, "/agent/conversations/") ||
		strings.HasPrefix(path, "/async/") || strings.HasPrefix(path, "/app/map/")
}
