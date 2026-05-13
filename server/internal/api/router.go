package api

import (
	"net/http"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/aimmetal-tech/1ztrip/internal/api/handler"
	"github.com/gin-gonic/gin"
)

func NewRouter(chatService agent.ChatService) *gin.Engine {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	chatHandler := handler.NewChatHandler(chatService)
	router.POST("/v1/chat/completions", chatHandler.CreateCompletion)

	return router
}
