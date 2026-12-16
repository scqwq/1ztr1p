package middleware

import (
	"net"
	"net/url"
	"strconv"
	"strings"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "userID"
	ContextUsernameKey = "username"
	WebSessionCookie   = "1ztrip_session"
	WebSessionHeader   = "X-1zTrip-Session"
	WebMapKeyHeader    = "X-1zTrip-Map-Key"
)

func SameWebOrigin(c *gin.Context) bool {
	origin, err := url.Parse(c.GetHeader("Origin"))
	if err != nil || origin.Host == "" {
		return false
	}
	return strings.EqualFold(origin.Host, c.Request.Host) &&
		(origin.Scheme == "https" || origin.Scheme == "http" && IsLoopbackWebHost(c.Request.Host))
}

func IsLoopbackWebHost(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "[::1]"
}

func AuthMiddleware(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := ""
		if strings.HasPrefix(header, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		} else if header == "" {
			token, _ = c.Cookie(WebSessionCookie)
			if token != "" && c.Request.Method != "GET" && c.Request.Method != "HEAD" && !SameWebOrigin(c) {
				apiresponse.Abort(c, constants.CodePermissionDenied)
				return
			}
		}
		if token == "" {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}

		// validate token and get claims
		claims, err := authService.ValidateToken(token)
		if err != nil {
			apiresponse.Abort(c, constants.CodeInvalidToken)
			return
		}

		c.Set(ContextUserIDKey, claims.Subject)
		c.Set(ContextUsernameKey, claims.Username)
		id, err := strconv.ParseUint(claims.Subject, 10, strconv.IntSize)
		if err != nil || id == 0 {
			apiresponse.Abort(c, constants.CodeInvalidToken)
			return
		}
		c.Request = c.Request.WithContext(usermodel.WithUser(c.Request.Context(), uint(id)))
		c.Next()
	}
}
