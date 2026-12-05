package database

import (
	"context"
	"fmt"
	"time"

	"benkyou_go/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectMySQL initializes GORM, configures the pool and verifies connectivity.
// It never creates or migrates database tables.
func ConnectMySQL(ctx context.Context, cfg config.MySQL) (*gorm.DB, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, err
	}
	lifetime, err := time.ParseDuration(cfg.ConnMaxLifetime)
	if err != nil || lifetime <= 0 || cfg.MaxIdleConns < 0 || cfg.MaxOpenConns <= 0 || cfg.MaxIdleConns > cfg.MaxOpenConns {
		return nil, fmt.Errorf("invalid MySQL connection pool configuration")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:               logger.Default.LogMode(cfg.LogLevel()),
		DisableAutomaticPing: true,
		TranslateError:       true,
	})
	if err != nil {
		return nil, fmt.Errorf("open MySQL: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get MySQL connection pool: %w", err)
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(lifetime)
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping MySQL: %w", err)
	}
	return db, nil
}
