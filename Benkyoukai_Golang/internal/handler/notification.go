package handler

import (
	"time"

	"benkyou_go/internal/server"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

type NotificationApi struct {
	notifications service.NotificationService
}

func (a NotificationApi) List(c *gin.Context) {
	page, ok := parsePage(c, c.Query("page"), true)
	if !ok {
		return
	}
	_, unread := c.GetQuery("unread")
	data, err := a.notifications.List(c.Request.Context(), currentUserID(c), page, unread)
	reply(c, "success", data, err)
}

func (a NotificationApi) Subscribe(c *gin.Context) {
	ctx := c.Request.Context()
	claims, err := server.Instance().JWT.ParseAccessToken(c.Query("token"))
	if err != nil {
		response.FailWithCode(401, "token非法", c)
		return
	}
	active, err := service.HasUserSession(ctx, claims)
	if err != nil || !active {
		response.FailWithCode(401, "用户未登录", c)
		return
	}
	events, unsubscribe := a.notifications.Subscribe(claims.UserID)
	defer unsubscribe()
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	expires := time.NewTimer(time.Until(claims.ExpiresAt.Time))
	defer expires.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-expires.C:
			return
		case <-ticker.C:
			active, err := service.HasUserSession(ctx, claims)
			if err != nil || !active {
				return
			}
			if _, err := c.Writer.WriteString(": keep-alive\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		case message := <-events:
			active, err := service.HasUserSession(ctx, claims)
			if err != nil || !active {
				return
			}
			c.SSEvent("message", message)
			c.Writer.Flush()
		}
	}
}
