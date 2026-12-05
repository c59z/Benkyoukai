package handler

import (
	"benkyou_go/internal/service"
	"github.com/gin-gonic/gin"
)

type FavoriteApi struct {
	favorites service.FavoriteService
}

func (a FavoriteApi) Add(c *gin.Context) {
	if id, ok := parseID(c, c.Query("articleId")); ok {
		reply(c, "收藏成功!", 1, a.favorites.Add(c.Request.Context(), currentUserID(c), id))
	}
}

func (a FavoriteApi) Remove(c *gin.Context) {
	if id, ok := parseID(c, c.Query("articleId")); ok {
		reply(c, "删除成功!", 0, a.favorites.Remove(c.Request.Context(), currentUserID(c), id))
	}
}

func (a FavoriteApi) List(c *gin.Context) {
	id, ok := parseID(c, c.Param("userId"))
	if !ok {
		return
	}
	page, ok := parsePage(c, c.Param("page"), false)
	if ok {
		data, err := a.favorites.List(c.Request.Context(), id, page)
		reply(c, "获取收藏列表成功", data, err)
	}
}

func (a FavoriteApi) IsFavorite(c *gin.Context) {
	if id, ok := parseID(c, c.Param("articleId")); ok {
		data, err := a.favorites.IsFavorite(c.Request.Context(), currentUserID(c), id)
		reply(c, "success", data, err)
	}
}
