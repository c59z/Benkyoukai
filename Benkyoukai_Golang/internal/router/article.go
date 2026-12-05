package router

import (
	"benkyou_go/internal/handler"
	"benkyou_go/internal/middleware"
	"benkyou_go/internal/service"
)

func (r *Router) registerArticleRoutes(h *handler.ArticleApi) {
	public := r.Public.Group("/article")
	public.GET("/Count", h.Count)
	public.GET("/randomRecommend", h.Recommend)
	public.GET("/getArticles", h.List)
	public.GET("/getArticleDetail/:id", h.Detail)
	public.GET("/getArticleDetail/:id/Comments", h.Comments)
	public.GET("/select", h.Search)
	public.PUT("/:id/viewed", h.Viewed)

	protected := r.Protected.Group("/article")
	protected.GET("/test/getAllArticles", middleware.RequirePermission(service.HasPermission, "sys:root"), h.All)
	protected.GET("/getArticlesByUser", h.ListMine)
	protected.GET("/getArticlesByUserId", h.ListByUser)
	protected.POST("/upload", h.Upload)
	protected.POST("/upload/del/:url", h.DeleteUpload)
	protected.POST("/postArticle", h.Post)
	protected.POST("/updateArticle", h.Update)
	protected.POST("/del/:id", h.Delete)
	protected.PUT("/:id/like", h.Like)
	protected.GET("/isLike/:articleId", h.IsLike)
	protected.POST("/addComment", h.AddComment)
	protected.POST("/addComment/", h.AddComment)
	protected.POST("/addReply", h.AddReply)
	protected.PUT("/comment/:id/like", h.LikeComment)
}
