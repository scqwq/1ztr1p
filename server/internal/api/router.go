package api

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/api/handler"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(chatService agent.ChatService, authService *auth.Service, logger *slog.Logger, db *gorm.DB, rateLimiter database.RateLimiter, genuiServices ...*agent.GenuiChatService) *gin.Engine {
	if os.Getenv(gin.EnvGinMode) == "Release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	router := gin.New()
	router.Use(middleware.CORS(), middleware.Recovery(logger), middleware.RequestLogger(logger))

	// 健康检查接口
	router.GET("/health", func(c *gin.Context) {
		apiresponse.Success(c, http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/errcode", func(c *gin.Context) {
		apiresponse.Success(c, http.StatusOK, constants.ErrCodeCatalogData())
	})

	// 注册authHandler并创建auth认证路由组
	authHandler := handler.NewAuthHandler(authService)
	authGroup := router.Group("/auth")
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)

	// 注册chatHandler
	chatHandler := handler.NewChatHandler(chatService)
	userRateLimiter := middleware.UserRateLimitMiddleware(rateLimiter, 10, time.Minute, logger)

	// 保留OpenAI Compatible接口
	router.POST("/v1/chat/completions", middleware.AuthMiddleware(authService), userRateLimiter, chatHandler.CreateCompletion)

	// 创建agent路由组
	agentGroup := router.Group("/agent")
	// 添加认证中间件
	agentGroup.Use(middleware.AuthMiddleware(authService), userRateLimiter)
	agentGroup.POST("/v1/chat/completions", chatHandler.CreateCompletion)

	if len(genuiServices) > 0 && genuiServices[0] != nil {
		// Register the GenUI endpoint for raw LLM streaming with A2UI tool calls.
		genuiHandler := handler.NewGenuiChatHandler(genuiServices[0])
		agentGroup.POST("/v1/chat/completions/genui", genuiHandler.CreateCompletion)
	}

	// 注册 ConversationHandler 负责处理将会话记录返回给前端的部分
	convHandler := handler.NewConversationHandler(chatService, db)
	// id为空返回用户对应的会话表
	agentGroup.GET("/conversations", convHandler.ListConversations())
	// id不为空返回对应会话的消息记录
	agentGroup.GET("/conversations/:conversation_id", convHandler.FindHistory())
	// 删除指定会话
	agentGroup.DELETE("/conversations/:conversation_id", convHandler.DeleteConversation())
	// 重命名指定会话
	agentGroup.PATCH("/conversations/:conversation_id", convHandler.RenameConversation())

	return router
}
