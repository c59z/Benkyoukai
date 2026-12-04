package initialize

import (
	"log"

	"benkyou_go/internal/config"
)

func InitConfig() *config.Config {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	return cfg
}
