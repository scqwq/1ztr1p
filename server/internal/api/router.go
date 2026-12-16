package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/aimmetal-tech/1ztrip/server/docs/swagger"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/api/handler"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/aimmetal-tech/1ztrip/web"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func NewRouter(chatService agent.ChatService, authService *auth.Service, logger *slog.Logger, db *gorm.DB, rateLimiter database.RateLimiter, mapService *mapsearch.Service, genuiServices ...*agent.GenuiChatService) *gin.Engine {
	return NewRouterWithAgentConfig(chatService, authService, logger, db, rateLimiter, mapService, config.AgentConfig{}, genuiServices...)
}

func NewRouterWithAgentConfig(chatService agent.ChatService, authService *auth.Service, logger *slog.Logger, db *gorm.DB, rateLimiter database.RateLimiter, mapService *mapsearch.Service, agentCfg config.AgentConfig, genuiServices ...*agent.GenuiChatService) *gin.Engine {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(gin.EnvGinMode))) {
	case gin.ReleaseMode:
		gin.SetMode(gin.ReleaseMode)
	case gin.DebugMode:
		gin.SetMode(gin.DebugMode)
	case gin.TestMode:
		gin.SetMode(gin.TestMode)
	}
	router := gin.New()
	router.Use(middleware.CORS(), middleware.Recovery(logger), middleware.RequestLogger(logger), middleware.ClientIdentityMiddleware())
	router.StaticFS("/web", web.FileSystem())
	if swaggerEnabled() {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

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
	registrationRate := middleware.RegistrationRateLimitMiddleware(rateLimiter, 30, time.Minute, logger)
	authGroup.GET("/registration", authHandler.RegistrationSettings)
	authGroup.POST("/register", registrationRate, authHandler.Register)
	authGroup.POST("/register/invite", registrationRate, authHandler.RegisterWithInvite)
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)
	authGroup.GET("/session", middleware.AuthMiddleware(authService), authHandler.Session)

	// 注册chatHandler
	chatHandler := handler.NewChatHandler(chatService)
	asyncStore := asyncjob.NewGormStore(db)
	asyncManager := asyncjob.NewManager(chatService, logger, asyncjob.WithStore(asyncStore), asyncjob.WithAgentConfig(agentCfg))
	if asyncStore != nil {
		if err := asyncManager.MarkInterrupted(context.Background()); err != nil && logger != nil {
			logger.Error("async_task_recovery_failed", slog.Any("error", err))
		}
	}
	asyncHandler := handler.NewAsyncHandler(chatHandler, asyncManager)
	ticketAsyncHandler := handler.NewTicketAsyncHandler(asyncManager, mapService)
	tripAsyncHandler := handler.NewTripAsyncHandler(asyncManager)
	var provider journey.Provider = journey.NewMCPProvider(nil)
	if service, ok := chatService.(interface{ JourneyProvider() journey.Provider }); ok {
		provider = service.JourneyProvider()
	}
	journeyStore := journey.NewStore(db)
	planner := journey.NewPlanner(provider, journey.LiveConnector{Places: mapService}).WithLogger(logger)
	if configured, ok := chatService.(interface{ SetJourneyPlanner(*journey.Planner) }); ok {
		configured.SetJourneyPlanner(planner)
	}
	workspace := &handler.WorkspaceHandler{Store: journeyStore, Chat: chatService, Planner: planner, Places: mapService}
	journeyHandler := handler.NewJourneyHandler(planner, journeyStore)
	userRateLimiter := middleware.UserRateLimitMiddleware(rateLimiter, 20, time.Minute, logger)
	modelRequired := requireUserModel(chatService)

	// 保留OpenAI Compatible接口
	router.POST("/v1/chat/completions", middleware.AuthMiddleware(authService), userRateLimiter, modelRequired, chatHandler.CreateCompletion)

	// 创建agent路由组
	agentGroup := router.Group("/agent")
	// 添加认证中间件
	agentGroup.Use(middleware.AuthMiddleware(authService), userRateLimiter)
	agentGroup.POST("/v1/chat/completions", modelRequired, chatHandler.CreateCompletion)
	agentGroup.GET("/v1/chat/options", chatHandler.WebOptions)
	agentGroup.POST("/v1/chat/stop", chatHandler.Stop)
	agentGroup.POST("/v1/chat/completions/json", modelRequired, chatHandler.CreateJSONCompletion)
	agentGroup.POST("/v1/chat/completions/async", modelRequired, asyncHandler.CreateChatCompletion)
	agentGroup.POST("/trips/async", modelRequired, tripAsyncHandler.Create)
	agentGroup.POST("/tickets/async", modelRequired, ticketAsyncHandler.Create)
	router.GET("/app/journey-cities", journeyHandler.Cities)
	agentGroup.POST("/journeys/search", journeyHandler.Search)
	agentGroup.POST("/journeys/search/page", journeyHandler.Page)
	work := agentGroup.Group("/workspaces/:id")
	work.GET("", workspace.Read)
	work.PUT("", workspace.Save)
	work.POST("/assist", modelRequired, workspace.Assist)
	work.POST("/confirm", workspace.Confirm)
	work.POST("/cancel", workspace.Cancel)
	agentGroup.GET("/journeys", journeyHandler.List)
	agentGroup.POST("/journeys", journeyHandler.Save)
	agentGroup.PUT("/journeys/:id", journeyHandler.Save)

	if len(genuiServices) > 0 && genuiServices[0] != nil {
		// Register the GenUI endpoint for raw LLM streaming with A2UI tool calls.
		genuiHandler := handler.NewGenuiChatHandler(genuiServices[0])
		agentGroup.POST("/v1/chat/completions/genui", modelRequired, genuiHandler.CreateCompletion)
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

	router.POST("/async", middleware.AuthMiddleware(authService), userRateLimiter, modelRequired, asyncHandler.CreateChatCompletion)
	router.GET("/async", middleware.AuthMiddleware(authService), userRateLimiter, asyncHandler.Get)
	router.GET("/async/tasks", middleware.AuthMiddleware(authService), userRateLimiter, asyncHandler.List)
	router.GET("/async/:async_id", middleware.AuthMiddleware(authService), userRateLimiter, asyncHandler.Get)
	router.DELETE("/async/:async_id", middleware.AuthMiddleware(authService), userRateLimiter, asyncHandler.Delete)

	if mapService != nil {
		mapHandler := handler.NewMapHandler(mapService)
		appGroup := router.Group("/app")
		appGroup.Use(middleware.AuthMiddleware(authService), userRateLimiter)
		appGroup.GET("/map/cities/search", mapHandler.SearchCities())
		appGroup.GET("/map/pois/search", mapHandler.SearchPois())
		appGroup.GET("/map/pois/nearby", mapHandler.SearchNearby())
		appGroup.GET("/map/pois/:poi_id", mapHandler.GetPoiDetail())
	}

	return router
}

func requireUserModel(chatService agent.ChatService) gin.HandlerFunc {
	service, ok := chatService.(interface {
		UserModelName(context.Context) (string, error)
	})
	return func(c *gin.Context) {
		if ok {
			name, err := service.UserModelName(c.Request.Context())
			if err != nil {
				if errors.Is(err, usermodel.ErrNotConfigured) {
					apiresponse.AbortWithMessage(c, constants.CodeBusinessError, usermodel.ErrNotConfigured.Error())
					return
				}
				apiresponse.Abort(c, constants.CodeInternalServerError)
				return
			}
			if name != "" {
				c.Request = c.Request.WithContext(usermodel.WithModelName(c.Request.Context(), name))
			}
		}
		c.Next()
	}
}

func swaggerEnabled() bool {
	enabled := strings.TrimSpace(strings.ToLower(os.Getenv("ENABLE_SWAGGER")))
	if enabled == "true" || enabled == "1" || enabled == "yes" {
		return true
	}
	return gin.Mode() != gin.ReleaseMode
}
