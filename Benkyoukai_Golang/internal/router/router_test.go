package router

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestJavaContractRoutes(t *testing.T) {
	r, err := New(gin.TestMode, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{
		"POST /user/register", "POST /user/login", "POST /user/logout", "POST /user/test",
		"POST /account/changePwd", "POST /account/uploadAvatar", "POST /account/uploadAvatar/del/:url",
		"POST /account/saveAvatar/:url", "GET /account/getUserInfo", "GET /account/getUserInfo/:id", "PUT /account/update",
		"GET /article/test/getAllArticles", "GET /article/Count", "GET /article/randomRecommend", "GET /article/getArticles",
		"GET /article/getArticlesByUser", "GET /article/getArticlesByUserId", "GET /article/getArticleDetail/:id", "GET /article/select",
		"POST /article/upload", "POST /article/upload/del/:url", "POST /article/postArticle", "POST /article/updateArticle",
		"POST /article/del/:id", "PUT /article/:id/viewed",
		"PUT /article/:id/like", "GET /article/isLike/:articleId", "POST /article/addComment",
		"POST /article/addReply", "GET /article/getArticleDetail/:id/Comments", "PUT /article/comment/:id/like",
		"POST /favorites/add", "POST /favorites/remove", "GET /favorites/list/:userId/:page", "GET /favorites/isFavorite/:articleId",
		"GET /kaiwa/info", "POST /kaiwa/getCurrentFiles", "GET /notification/get", "GET /sse/subscribe",
	}
	if len(expected) != 39 {
		t.Fatalf("expected 39 Java routes, got %d", len(expected))
	}
	routes := make(map[string]bool)
	for _, route := range r.Engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, route := range append(expected, "POST /article/addComment/", "POST /uploadAvatar/del/:url", "GET /healthz") {
		if !routes[route] {
			t.Errorf("missing route %s", route)
		}
		delete(routes, route)
	}
	if len(routes) != 0 {
		t.Errorf("unexpected routes: %v", routes)
	}
}
