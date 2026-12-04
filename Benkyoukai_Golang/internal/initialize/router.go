package initialize

import (
	"log"

	"benkyou_go/internal/router"
	"benkyou_go/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func InitRouter(mode string, tokens *jwt.Manager) *gin.Engine {
	routes, err := router.New(mode, tokens)
	if err != nil {
		log.Fatalf("Failed to initialize router: %v", err)
	}
	return routes.Engine
}
