package router

import "github.com/gin-gonic/gin"

type userHandler interface {
	Login(*gin.Context)
	Register(*gin.Context)
	Logout(*gin.Context)
}

func (r *Router) registerUserRoutes(h userHandler) {
	public := r.Public.Group("/user")
	public.POST("/login", h.Login)
	public.POST("/register", h.Register)

	r.Protected.POST("/user/logout", h.Logout)
}
