// Package response provides the same code/msg/data envelope as the Java API.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	Success   = 200
	NeedLogin = 401
	Forbidden = 403
	Error     = 500
)

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// Result deliberately returns HTTP 200 for application-level status codes so the
// existing Vue response interceptor can handle response.data.code == 401.
func Result(code int, data any, message string, c *gin.Context) {
	c.JSON(http.StatusOK, Response{Code: code, Msg: message, Data: data})
}

func OK(c *gin.Context) { Result(Success, nil, "操作成功", c) }

func OKWithData(data any, c *gin.Context) { Result(Success, data, "操作成功", c) }

func OKWithMessage(message string, c *gin.Context) { Result(Success, nil, message, c) }

func FailWithCode(code int, message string, c *gin.Context) { Result(code, nil, message, c) }

func FailWithMessage(message string, c *gin.Context) { FailWithCode(Error, message, c) }

func NoAuth(c *gin.Context) { FailWithCode(NeedLogin, "需要登录后操作", c) }

func NoPermission(c *gin.Context) { FailWithCode(Forbidden, "无权限操作", c) }
