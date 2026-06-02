package response

import (
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/gin-gonic/gin"
)

type Body struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    any               `json:"data"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Body{
		ErrCode: constants.CodeSuccess,
		ErrMsg:  constants.ErrCodeMessage(constants.CodeSuccess),
		Data:    data,
	})
}

func Error(c *gin.Context, code constants.ErrCode) {
	ErrorWithMessage(c, code, "")
}

func ErrorWithMessage(c *gin.Context, code constants.ErrCode, message string) {
	if message == "" {
		message = constants.ErrCodeMessage(code)
	}
	c.JSON(constants.ErrCodeHTTPStatus(code), Body{
		ErrCode: code,
		ErrMsg:  message,
		Data:    nil,
	})
}

func Abort(c *gin.Context, code constants.ErrCode) {
	AbortWithMessage(c, code, "")
}

func AbortWithMessage(c *gin.Context, code constants.ErrCode, message string) {
	if message == "" {
		message = constants.ErrCodeMessage(code)
	}
	c.AbortWithStatusJSON(constants.ErrCodeHTTPStatus(code), Body{
		ErrCode: code,
		ErrMsg:  message,
		Data:    nil,
	})
}

func SSEErrorBody(code constants.ErrCode, message string) Body {
	if message == "" {
		message = constants.ErrCodeMessage(code)
	}
	return Body{
		ErrCode: code,
		ErrMsg:  message,
		Data:    nil,
	}
}
