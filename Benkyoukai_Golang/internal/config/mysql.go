package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm/logger"
)

type MySQL struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	DBName          string `yaml:"db_name"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	Charset         string `yaml:"charset"`
	Location        string `yaml:"location"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
	LogMode         string `yaml:"log_mode"`
}

// DSN uses the MySQL driver's configuration instead of concatenating credentials.
func (m MySQL) DSN() (string, error) {
	if m.Host == "" || m.Port < 1 || m.Port > 65535 || m.DBName == "" || m.Username == "" {
		return "", fmt.Errorf("invalid MySQL host, port, database or username")
	}
	loc, err := time.LoadLocation(m.Location)
	if err != nil {
		return "", fmt.Errorf("invalid MySQL location: %w", err)
	}
	cfg := mysqldriver.NewConfig()
	cfg.User, cfg.Passwd, cfg.DBName = m.Username, m.Password, m.DBName
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	cfg.ParseTime, cfg.Loc = true, loc
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 5*time.Second, 10*time.Second, 10*time.Second
	cfg.Params = map[string]string{"charset": m.Charset}
	return cfg.FormatDSN(), nil
}

func (m MySQL) LogLevel() logger.LogLevel {
	switch strings.ToLower(m.LogMode) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
