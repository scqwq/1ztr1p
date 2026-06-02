package handler

import (
	"encoding/json"
	"fmt"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/gin-gonic/gin"
)

func responseModel(model string) string {
	if model == "" {
		return "default"
	}
	return model
}

func writeSSE(c *gin.Context, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := c.Writer.WriteString("data: "); err != nil {
		return err
	}
	if _, err := c.Writer.Write(payload); err != nil {
		return err
	}
	if _, err := c.Writer.WriteString("\n\n"); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

func writeSSEComment(c *gin.Context, comment string) error {
	if _, err := c.Writer.WriteString(fmt.Sprintf(": %s\n\n", comment)); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

func writeSSEDone(c *gin.Context) error {
	if _, err := c.Writer.WriteString("data: [DONE]\n\n"); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

func writeSuccess(c *gin.Context, status int, data any) {
	apiresponse.Success(c, status, data)
}

func writeCodeError(c *gin.Context, code constants.ErrCode) {
	apiresponse.Error(c, code)
}

func writeCodeErrorMessage(c *gin.Context, code constants.ErrCode, message string) {
	apiresponse.ErrorWithMessage(c, code, message)
}
