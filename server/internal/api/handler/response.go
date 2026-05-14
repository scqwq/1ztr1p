package handler

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

func responseModel(model string) string {
	if model == "" {
		return "default"
	}
	return model
}

func writeSSE(c *gin.Context, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	_, _ = c.Writer.WriteString("data: ")
	_, _ = c.Writer.Write(payload)
	_, _ = c.Writer.WriteString("\n\n")
	c.Writer.Flush()
}

func writeError(c *gin.Context, status int, errorType string, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"type":    errorType,
			"message": message,
		},
	})
}
