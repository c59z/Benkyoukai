package initialize

import (
	"log"

	"benkyou_go/internal/router"
	"benkyou_go/internal/server"
	"benkyou_go/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func InitRouter(mode string, tokens *jwt.Manager) *gin.Engine {
	routes, err := router.New(mode, tokens)
	if err != nil {
		log.Fatalf("Failed to initialize router: %v", err)
	}
	media := server.Instance().Config.Media
	routes.Public.Static("/img", media.Images)
	routes.Public.Static("/audio", media.Audio)
	return routes.Engine
}
