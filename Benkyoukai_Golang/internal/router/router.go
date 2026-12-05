package router

import (
	"net/http"

	"benkyou_go/internal/handler"
	"benkyou_go/internal/middleware"
	"benkyou_go/internal/service"
	"benkyou_go/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// Router keeps public and authenticated route groups available for future handlers.
type Router struct {
	Engine    *gin.Engine
	Public    *gin.RouterGroup
	Protected *gin.RouterGroup
	Anonymous *gin.RouterGroup
}

func New(mode string, tokens *jwt.Manager) (*Router, error) {
	gin.SetMode(mode)
	engine := gin.New()
	// SSE authentication uses a query token; do not put it in access logs.
	engine.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/sse/subscribe"}}), gin.Recovery())
	engine.Use(cors)
	if err := engine.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	public := engine.Group("")
	public.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	protected := engine.Group("", middleware.JWTAuth(tokens, service.HasUserSession))

	anonymous := engine.Group("", middleware.AnonymousOnly(tokens, service.HasUserSession))
	r := &Router{Engine: engine, Public: public, Protected: protected, Anonymous: anonymous}
	r.registerUserRoutes(&handler.UserApi{})
	r.registerAccountRoutes(&handler.AccountApi{})
	r.registerArticleRoutes(&handler.ArticleApi{})
	r.registerFavoriteRoutes(&handler.FavoriteApi{})
	r.registerKaiwaRoutes(&handler.KaiwaApi{})
	r.registerNotificationRoutes(&handler.NotificationApi{})

	return r, nil
}

func cors(c *gin.Context) {
	if origin := c.GetHeader("Origin"); origin != "" {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, PUT, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, token, Authorization, x-access-token, Range")
		c.Header("Access-Control-Expose-Headers", "Content-Range, Accept-Ranges")
		c.Header("Access-Control-Max-Age", "3600")
		c.Writer.Header().Add("Vary", "Origin")
	}
	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}
