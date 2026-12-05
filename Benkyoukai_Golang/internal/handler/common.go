package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"benkyou_go/internal/middleware"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

func reply(c *gin.Context, msg string, data any, err error) {
	if err == nil {
		response.Result(response.Success, data, msg, c)
		return
	}
	var business *service.BusinessError
	if errors.As(err, &business) {
		response.Result(business.Code, business.Data, business.Msg, c)
		return
	}
	log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	response.FailWithMessage("操作失败", c)
}

func parseID(c *gin.Context, value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		response.FailWithCode(400, "参数错误", c)
		return 0, false
	}
	return id, true
}

func parsePage(c *gin.Context, value string, clamp bool) (int, bool) {
	page, err := strconv.ParseInt(value, 10, 32)
	if err != nil || (!clamp && page <= 0) {
		response.FailWithCode(400, "页码错误", c)
		return 0, false
	}
	if page <= 0 {
		page = 1
	}
	return int(page), true
}

func currentUserID(c *gin.Context) int64 {
	claims, _ := middleware.GetClaims(c)
	return claims.UserID
}

func upload(c *gin.Context, avatar bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5*1024*1024)
	file, err := c.FormFile("file")
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.FailWithCode(400, "文件大小不能大于2MB", c)
		} else {
			response.FailWithCode(400, "请上传文件!", c)
		}
		return
	}
	url, err := (service.MediaService{}).Upload(currentUserID(c), file, avatar)
	reply(c, "操作成功", url, err)
}
