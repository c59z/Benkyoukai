package initialize

import (
	"context"
	"log"
	"time"

	"benkyou_go/internal/config"
	"benkyou_go/internal/database"
	"gorm.io/gorm"
)

func InitMysql(cfg config.MySQL) *gorm.DB {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.ConnectMySQL(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	log.Print("MySQL connected")
	return db
}
