package api

import (
	"log/slog"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/api/handler"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/gin-gonic/gin"
)

func RegisterAccountRoutes(router *gin.Engine, accounts *auth.Service, models *usermodel.Store, limiter database.RateLimiter, logger *slog.Logger) {
	h := handler.NewAccountHandler(accounts, models)
	authenticated := middleware.AuthMiddleware(accounts)
	rateLimit := middleware.UserRateLimitMiddleware(limiter, 20, time.Minute, logger)
	account := router.Group("/account", authenticated, rateLimit)
	account.GET("/model", h.ModelSettings)
	account.PUT("/model", h.SaveModel)
	account.DELETE("/model", h.DeleteModel)
	account.POST("/model/test", h.TestModel)
	admin := router.Group("/admin", authenticated, rateLimit)
	admin.GET("/users", h.Users)
	admin.PATCH("/users/:id", h.Moderate)
	admin.POST("/invites", h.IssueInvite)
}
