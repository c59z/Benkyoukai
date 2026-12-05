package handler

import (
	"benkyou_go/internal/dto/request"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/response"
	"github.com/gin-gonic/gin"
)

type ArticleApi struct {
	articles service.ArticleService
}

func (a ArticleApi) All(c *gin.Context) {
	data, err := a.articles.All(c.Request.Context())
	reply(c, "获取成功", data, err)
}

func (a ArticleApi) Count(c *gin.Context) {
	data, err := a.articles.Count(c.Request.Context())
	reply(c, "success", data, err)
}

func (a ArticleApi) Recommend(c *gin.Context) {
	data, err := a.articles.Recommend(c.Request.Context())
	reply(c, "获取每日推荐成功", data, err)
}

func (a ArticleApi) list(c *gin.Context, userID *int64) {
	page, ok := parsePage(c, c.Query("page"), false)
	if !ok {
		return
	}
	data, err := a.articles.List(c.Request.Context(), page, userID)
	reply(c, "获取文章成功", data, err)
}

func (a ArticleApi) List(c *gin.Context) { a.list(c, nil) }

func (a ArticleApi) ListMine(c *gin.Context) {
	id := currentUserID(c)
	a.list(c, &id)
}

func (a ArticleApi) ListByUser(c *gin.Context) {
	id, ok := parseID(c, c.Query("userId"))
	if ok {
		a.list(c, &id)
	}
}

func (a ArticleApi) Detail(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		data, err := a.articles.Detail(c.Request.Context(), id)
		reply(c, "文章详情获取成功", data, err)
	}
}

func (a ArticleApi) Search(c *gin.Context) {
	keyword, ok := c.GetQuery("kw")
	if !ok {
		response.FailWithCode(400, "请输入要查询的关键字", c)
		return
	}
	data, err := a.articles.Search(c.Request.Context(), keyword)
	reply(c, "success", data, err)
}

func (a ArticleApi) Upload(c *gin.Context) { upload(c, false) }

func (a ArticleApi) DeleteUpload(c *gin.Context) {
	reply(c, "删除成功!", nil, (service.MediaService{}).Delete(currentUserID(c), c.Param("url"), false))
}

func (a ArticleApi) Post(c *gin.Context) {
	var req request.PostedArticle
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, "发布失败", c)
		return
	}
	reply(c, "发布成功", nil, a.articles.Post(c.Request.Context(), currentUserID(c), req))
}

func (a ArticleApi) Update(c *gin.Context) {
	var req request.PostedArticle
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, "修改失败", c)
		return
	}
	reply(c, "修改成功!", nil, a.articles.Update(c.Request.Context(), currentUserID(c), req))
}

func (a ArticleApi) Delete(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		reply(c, "删除成功", nil, a.articles.Delete(c.Request.Context(), currentUserID(c), id))
	}
}

func (a ArticleApi) Viewed(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		reply(c, "viewed", nil, a.articles.Viewed(c.Request.Context(), id))
	}
}

func (a ArticleApi) Like(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		state, msg, err := a.articles.Like(c.Request.Context(), currentUserID(c), id)
		reply(c, msg, state, err)
	}
}

func (a ArticleApi) IsLike(c *gin.Context) {
	if id, ok := parseID(c, c.Param("articleId")); ok {
		state, err := a.articles.IsLike(c.Request.Context(), currentUserID(c), id)
		reply(c, "success", state, err)
	}
}

func (a ArticleApi) AddComment(c *gin.Context) { a.addComment(c, false) }
func (a ArticleApi) AddReply(c *gin.Context)   { a.addComment(c, true) }

func (a ArticleApi) addComment(c *gin.Context, isReply bool) {
	var req request.Comment
	message, failure := "评论成功!", "评论失败!"
	if isReply {
		message, failure = "回复成功!", "回复失败!"
	}
	if c.ShouldBindJSON(&req) != nil {
		response.FailWithCode(400, failure, c)
		return
	}
	reply(c, message, nil, a.articles.AddComment(c.Request.Context(), currentUserID(c), req, isReply))
}

func (a ArticleApi) Comments(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		data, err := a.articles.Comments(c.Request.Context(), id)
		reply(c, "获取评论成功", data, err)
	}
}

func (a ArticleApi) LikeComment(c *gin.Context) {
	if id, ok := parseID(c, c.Param("id")); ok {
		msg, err := a.articles.LikeComment(c.Request.Context(), currentUserID(c), id)
		reply(c, msg, nil, err)
	}
}
