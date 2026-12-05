package handler

import (
	"errors"
	"strconv"

	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/middleware"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccountApi struct {
	accountService service.AccountService
}

func (a AccountApi) ChangePassword(c *gin.Context) {
	var req request.ChangePassword
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, "修改密码失败", c)
		return
	}
	reply(c, "修改密码成功,请重新登录", nil,
		a.accountService.ChangePassword(c.Request.Context(), currentUserID(c), req))
}

func (a AccountApi) Update(c *gin.Context) {
	var req request.UpdateUserInfo
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, "修改失败", c)
		return
	}
	reply(c, "修改成功", nil, a.accountService.Update(c.Request.Context(), currentUserID(c), req))
}

func (a AccountApi) UploadAvatar(c *gin.Context) { upload(c, true) }

func (a AccountApi) DeleteAvatar(c *gin.Context) {
	reply(c, "删除成功!", nil, (service.MediaService{}).Delete(currentUserID(c), c.Param("url"), true))
}

func (a AccountApi) SaveAvatar(c *gin.Context) {
	reply(c, "更换头像成功!", nil, a.accountService.SaveAvatar(c.Request.Context(), currentUserID(c), c.Param("url")))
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
