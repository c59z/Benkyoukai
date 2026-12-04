package handler

import (
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserApi struct {
	userService service.UserService
}

func (u *UserApi) Register(c *gin.Context) {
	var req request.Register
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(400, "注册请求格式错误", c)
		return
	}

	if msg := req.ValidationMessage(); msg != "" {
		response.FailWithCode(400, msg, c)
		return
	}
	if err := u.userService.Register(c.Request.Context(), req); err != nil {
		response.FailWithMessage("注册失败", c)
		return
	}
	response.OKWithMessage("用户注册成功!", c)
}

func (u *UserApi) Login(c *gin.Context) {

}

func (u *UserApi) Logout(c *gin.Context) {

}
