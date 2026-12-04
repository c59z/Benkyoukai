package server

import (
	"log"
	"sync"

	"benkyou_go/internal/config"
	"benkyou_go/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Server holds the shared resources of this process. Each resource is initialized
// by its own package during startup, before the HTTP server accepts requests.
type Server struct {
	Config *config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	JWT    *jwt.Manager
	Router *gin.Engine

	closeOnce sync.Once
}

var instance = sync.OnceValue(func() *Server { return &Server{} })

// Instance always returns the same Server for the lifetime of the process.
// The startup entry point must initialize its resources before using them.
func Instance() *Server {
	return instance()
}

func (s *Server) Run() {
	if s.Config == nil || s.DB == nil || s.Redis == nil || s.JWT == nil || s.Router == nil {
		s.Close()
		log.Fatal("Server is not initialized")
	}
	log.Printf("Server listening on %s", s.Config.System.Addr())
	if err := s.Router.Run(s.Config.System.Addr()); err != nil {
		s.Close()
		log.Fatalf("Failed to run server: %v", err)
	}
}

// Close releases the shared clients and logs any cleanup errors internally.
func (s *Server) Close() {
	s.closeOnce.Do(func() {
		if s.Redis != nil {
			if err := s.Redis.Close(); err != nil {
				log.Printf("Failed to close Redis: %v", err)
			}
		}
		if s.DB != nil {
			sqlDB, err := s.DB.DB()
			if err == nil {
				err = sqlDB.Close()
			}
			if err != nil {
				log.Printf("Failed to close MySQL: %v", err)
			}
		}
	})
}
