package handler

import (
	"errors"
	"strconv"

	"benkyou_go/internal/middleware"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccountApi struct {
	accountService service.AccountService
}

func (a AccountApi) GetUserInfo(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.NoAuth(c)
		return
	}
	userID := claims.UserID
	if rawID := c.Param("id"); rawID != "" {
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			response.FailWithCode(400, "用户ID格式错误", c)
			return
		}
		userID = id
	}
	userInfo, err := a.accountService.GetUserInfo(c.Request.Context(), userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.FailWithCode(400, "用户不存在", c)
		return
	}
	if err != nil {
		response.FailWithMessage("获取用户信息失败", c)
		return
	}
	response.Result(response.Success, userInfo, "获取用户基本信息成功", c)
}
