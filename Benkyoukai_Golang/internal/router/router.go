package router

import (
	"benkyou_go/internal/middleware"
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
	protected := engine.Group("", middleware.JWTAuth(tokens))
	// Keep the existing demo route unchanged; no business API is registered yet.
	public.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello Benkyoukai"})
	})
	return &Router{Engine: engine, Public: public, Protected: protected}, nil
}
