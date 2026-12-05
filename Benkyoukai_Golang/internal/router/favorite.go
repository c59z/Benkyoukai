package router

import "benkyou_go/internal/handler"

func (r *Router) registerFavoriteRoutes(h *handler.FavoriteApi) {
	group := r.Protected.Group("/favorites")
	group.POST("/add", h.Add)
	group.POST("/remove", h.Remove)
	group.GET("/list/:userId/:page", h.List)
	group.GET("/isFavorite/:articleId", h.IsFavorite)
}
