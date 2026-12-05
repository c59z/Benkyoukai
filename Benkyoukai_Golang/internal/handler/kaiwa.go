package handler

import (
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

type KaiwaApi struct {
	kaiwa service.KaiwaService
}

func (a KaiwaApi) Info(c *gin.Context) {
	data, err := a.kaiwa.List(c.Request.Context(), nil)
	reply(c, "获取会话练习成功", data, err)
}

func (a KaiwaApi) Files(c *gin.Context) {
	var req request.KaiwaPath
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, "参数错误", c)
		return
	}
	data, err := a.kaiwa.List(c.Request.Context(), &req.Path)
	reply(c, "success", data, err)
}
