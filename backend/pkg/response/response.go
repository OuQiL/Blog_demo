package response

import (
	"net/http"

	"backend/pkg/ecode"

	"github.com/gin-gonic/gin"
)

// Response 响应
type ResponseData struct {
	Code    int    `json:"code"`           // 状态码
	Message string `json:"message"`        // 消息
	Data    any    `json:"data,omitempty"` // 数据
}

// Error 使用错误码错误响应
func Error(c *gin.Context, code int) {
	c.JSON(http.StatusOK, ResponseData{
		Code:    code,
		Message: ecode.GetMsg(code),
		Data:    nil,
	})
}

// ErrorWithMsg 使用自定义消息错误响应
func ErrorWithMsg(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, &ResponseData{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// Success 成功响应
func Success(c *gin.Context, data ...any) {
	msg := "操作成功"
	c.JSON(http.StatusOK, ResponseData{
		Code:    ecode.Success,
		Message: msg,
		Data:    data,
	})
}

// BadRequest 400错误
func BadRequest(c *gin.Context, message ...string) {
	msg := "请求参数错误"
	if len(message) > 0 {
		msg = message[0]
	}

	c.JSON(http.StatusOK, ResponseData{
		Code:    ecode.ErrParam,
		Message: msg,
	})
}

// Unauthorized 401错误
func Unauthorized(c *gin.Context, message ...string) {
	msg := "未授权"
	if len(message) > 0 {
		msg = message[0]
	}

	c.JSON(http.StatusOK, ResponseData{
		Code:    ecode.ErrUnauthorized,
		Message: msg,
	})
}

// Forbidden 403错误
func Forbidden(c *gin.Context, message ...string) {
	msg := "禁止访问"
	if len(message) > 0 {
		msg = message[0]
	}

	c.JSON(http.StatusOK, ResponseData{
		Code:    ecode.ErrForbidden,
		Message: msg,
	})
}

// NotFound 404错误
func NotFound(c *gin.Context, message ...string) {
	msg := "资源不存在"
	if len(message) > 0 {
		msg = message[0]
	}

	c.JSON(http.StatusOK, ResponseData{
		Code:    ecode.ErrNotFound,
		Message: msg,
	})
}
