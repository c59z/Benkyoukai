package router

import "github.com/gin-gonic/gin"

type AccountRouter interface {
	GetUserInfo(c *gin.Context)
}

func (r *Router) registerAccountRoutes(a AccountRouter) {
	account := r.Protected.Group("/account")
	account.GET("/getUserInfo", a.GetUserInfo)
	account.GET("/getUserInfo/:id", a.GetUserInfo)
}
