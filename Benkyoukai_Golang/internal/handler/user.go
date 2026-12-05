package handler

import (
	"errors"

	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/middleware"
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
		if errors.Is(err, service.ErrUsernameTaken) {
			response.FailWithCode(400, service.ErrUsernameTaken.Error(), c)
			return
		}
		response.FailWithMessage("注册失败", c)
		return
	}
	response.OKWithMessage("用户注册成功!", c)
}

func (u *UserApi) Login(c *gin.Context) {
	var req request.Login
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(400, "登录请求格式错误", c)
		return
	}
	if msg := req.ValidationMessage(); msg != "" {
		response.FailWithCode(400, msg, c)
		return
	}
	token, err := u.userService.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.FailWithCode(400, err.Error(), c)
			return
		}
		response.FailWithCode(400, "登录失败", c)
		return
	}
	response.Result(response.Success, gin.H{"token": token}, "登录成功", c)
}

func (u *UserApi) Test(c *gin.Context) {
	response.OKWithMessage("只有登录了才能看见", c)
}

func (u *UserApi) Logout(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.NoAuth(c)
		return
	}
	if err := u.userService.Logout(c.Request.Context(), claims); err != nil {
		response.FailWithMessage("退出失败", c)
		return
	}
	response.OKWithMessage("退出成功", c)
}
