package router

import "benkyou_go/internal/handler"

func (r *Router) registerKaiwaRoutes(h *handler.KaiwaApi) {
	group := r.Public.Group("/kaiwa")
	group.GET("/info", h.Info)
	group.POST("/getCurrentFiles", h.Files)
}
