package api

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/api/handler"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/gin-gonic/gin"
)

func NewRouter(chatService agent.ChatService, logger *slog.Logger) *gin.Engine {
	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(middleware.Recovery(logger), middleware.RequestLogger(logger))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	// 注册chatHandler
	chatHandler := handler.NewChatHandler(chatService)
	router.POST("/v1/chat/completions", chatHandler.CreateCompletion)

	return router
}
