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
}

func New(mode string, tokens *jwt.Manager) (*Router, error) {
	gin.SetMode(mode)
	engine := gin.Default()
	if err := engine.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	public := engine.Group("")
	public.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	protected := engine.Group("", middleware.JWTAuth(tokens, service.HasUserSession))

	r := &Router{Engine: engine, Public: public, Protected: protected}
	r.registerUserRoutes(&handler.UserApi{})
	r.registerAccountRoutes(&handler.AccountApi{})

	return r, nil
}
