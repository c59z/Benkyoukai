package initialize

import (
	"log"
	"time"

	"benkyou_go/internal/config"
	"benkyou_go/pkg/jwt"
)

// InitJWT converts YAML JWT settings into the shared token manager.
func InitJWT(cfg config.JWT) *jwt.Manager {
	accessTTL, err := time.ParseDuration(cfg.AccessTokenExpiryTime)
	if err != nil {
		log.Fatalf("Invalid access token expiry: %v", err)
	}
	refreshTTL, err := time.ParseDuration(cfg.RefreshTokenExpiryTime)
	if err != nil {
		log.Fatalf("Invalid refresh token expiry: %v", err)
	}
	manager, err := jwt.New(jwt.Options{
		AccessSecret: cfg.AccessTokenSecret, RefreshSecret: cfg.RefreshTokenSecret,
		AccessTTL: accessTTL, RefreshTTL: refreshTTL, Issuer: cfg.Issuer, Audience: cfg.Audience,
	})
	if err != nil {
		log.Fatalf("Failed to initialize JWT: %v", err)
	}
	return manager
}
