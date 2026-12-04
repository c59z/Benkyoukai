package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"benkyou_go/internal/config"
	"benkyou_go/internal/database"
	"benkyou_go/internal/router"
	"benkyou_go/pkg/jwt"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		return err
	}
	accessTTL, err := time.ParseDuration(cfg.JWT.AccessTokenExpiryTime)
	if err != nil {
		return fmt.Errorf("invalid access token expiry: %w", err)
	}
	refreshTTL, err := time.ParseDuration(cfg.JWT.RefreshTokenExpiryTime)
	if err != nil {
		return fmt.Errorf("invalid refresh token expiry: %w", err)
	}
	tokens, err := jwt.New(jwt.Options{
		AccessSecret: cfg.JWT.AccessTokenSecret, RefreshSecret: cfg.JWT.RefreshTokenSecret,
		AccessTTL: accessTTL, RefreshTTL: refreshTTL, Issuer: cfg.JWT.Issuer, Audience: cfg.JWT.Audience,
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.ConnectMySQL(ctx, cfg.MySQL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	log.Print("MySQL connected")
	cache, err := database.ConnectRedis(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer cache.Close()
	log.Print("Redis connected")
	cancel()
	routes, err := router.New(cfg.System.Env, tokens)
	if err != nil {
		return err
	}
	log.Printf("Server listening on %s", cfg.System.Addr())
	return routes.Engine.Run(cfg.System.Addr())
}
