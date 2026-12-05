package router

import "benkyou_go/internal/handler"

func (r *Router) registerNotificationRoutes(h *handler.NotificationApi) {
	r.Protected.GET("/notification/get", h.List)
	r.Public.GET("/sse/subscribe", h.Subscribe)
}
