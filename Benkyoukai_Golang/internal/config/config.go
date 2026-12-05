package config

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config groups application configuration, following the reference project's YAML layout.
type Config struct {
	System System `yaml:"system"`
	MySQL  MySQL  `yaml:"mysql"`
	Redis  Redis  `yaml:"redis"`
	JWT    JWT    `yaml:"jwt"`
	Media  Media  `yaml:"media"`
}

type Media struct {
	Images string `yaml:"images"`
	Audio  string `yaml:"audio"`
	URL    string `yaml:"public_image_url"`
}

type System struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
}

func (s System) Addr() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}

type Redis struct {
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type JWT struct {
	AccessTokenSecret      string `yaml:"access_token_secret"`
	RefreshTokenSecret     string `yaml:"refresh_token_secret"`
	AccessTokenExpiryTime  string `yaml:"access_token_expiry_time"`
	RefreshTokenExpiryTime string `yaml:"refresh_token_expiry_time"`
	Issuer                 string `yaml:"issuer"`
	Audience               string `yaml:"audience"`
}

// Load reads the shared config, then optional local overrides and environment variables.
func Load(path string) (*Config, error) {
	var cfg Config
	if err := readYAML(path, &cfg); err != nil {
		return nil, err
	}
	if filepath.Base(path) == "config.yaml" {
		localPath := filepath.Join(filepath.Dir(path), "config.local.yaml")
		if err := readYAML(localPath, &cfg); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}

	if err := cfg.applyEnv(); err != nil {
		return nil, err
	}
	if cfg.System.Port < 1 || cfg.System.Port > 65535 || cfg.System.Host == "" {
		return nil, errors.New("invalid system host or port")
	}
	switch cfg.System.Env {
	case "debug", "release", "test":
	default:
		return nil, errors.New("system.env must be debug, release or test")
	}
	return &cfg, nil
}

func readYAML(path string, cfg *Config) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open config %s: %w", path, err)
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err != nil {
		return fmt.Errorf("decode config %s: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("config %s must contain a single YAML document", path)
	}
	return nil
}

func (c *Config) applyEnv() error {
	for key, field := range map[string]*string{
		"BENKYOUKAI_HOST":               &c.System.Host,
		"MYSQL_HOST":                    &c.MySQL.Host,
		"BENKYOUKAI_IMAGES":             &c.Media.Images,
		"BENKYOUKAI_AUDIO":              &c.Media.Audio,
		"BENKYOUKAI_IMAGE_URL":          &c.Media.URL,
		"REDIS_ADDRESS":                 &c.Redis.Address,
		"MYSQL_PASSWORD":                &c.MySQL.Password,
		"REDIS_PASSWORD":                &c.Redis.Password,
		"BENKYOUKAI_JWT_ACCESS_SECRET":  &c.JWT.AccessTokenSecret,
		"BENKYOUKAI_JWT_REFRESH_SECRET": &c.JWT.RefreshTokenSecret,
	} {
		if value, ok := os.LookupEnv(key); ok {
			*field = value
		}
	}
	for key, field := range map[string]*int{"MYSQL_PORT": &c.MySQL.Port, "BENKYOUKAI_PORT": &c.System.Port} {
		if value, ok := os.LookupEnv(key); ok {
			port, err := strconv.Atoi(value)
			if err != nil || port < 1 || port > 65535 {
				return fmt.Errorf("invalid port in %s", key)
			}
			*field = port
		}
	}
	if value, ok := os.LookupEnv("REDIS_PORT"); ok {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return errors.New("invalid port in REDIS_PORT")
		}
		host, _, err := net.SplitHostPort(c.Redis.Address)
		if err != nil {
			return fmt.Errorf("invalid redis address: %w", err)
		}
		c.Redis.Address = net.JoinHostPort(host, strconv.Itoa(port))
	}
	return nil
}
