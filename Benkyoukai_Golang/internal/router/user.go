package router

import "github.com/gin-gonic/gin"

type userHandler interface {
	Login(*gin.Context)
	Register(*gin.Context)
	Logout(*gin.Context)
	Test(*gin.Context)
}

func (r *Router) registerUserRoutes(h userHandler) {
	public := r.Anonymous.Group("/user")
	public.POST("/login", h.Login)
	public.POST("/register", h.Register)

	r.Protected.POST("/user/logout", h.Logout)
	r.Protected.POST("/user/test", h.Test)
}
