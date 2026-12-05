package router

import "github.com/gin-gonic/gin"

type AccountRouter interface {
	GetUserInfo(c *gin.Context)
	ChangePassword(*gin.Context)
	Update(*gin.Context)
	UploadAvatar(*gin.Context)
	DeleteAvatar(*gin.Context)
	SaveAvatar(*gin.Context)
}

func (r *Router) registerAccountRoutes(a AccountRouter) {
	account := r.Protected.Group("/account")
	account.GET("/getUserInfo", a.GetUserInfo)
	account.GET("/getUserInfo/:id", a.GetUserInfo)
	account.POST("/changePwd", a.ChangePassword)
	account.PUT("/update", a.Update)
	account.POST("/uploadAvatar", a.UploadAvatar)
	account.POST("/uploadAvatar/del/:url", a.DeleteAvatar)
	account.POST("/saveAvatar/:url", a.SaveAvatar)
	r.Protected.POST("/uploadAvatar/del/:url", a.DeleteAvatar)
}
