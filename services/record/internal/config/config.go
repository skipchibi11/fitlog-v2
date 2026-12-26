// Package config は環境変数からサービスの設定を読み込む。
package config

import (
	"errors"
	"fmt"
	"strconv"
)

const defaultPort = "8080"

type Config struct {
	Port        string
	DatabaseURL string
}

// Load は getenv（通常は os.Getenv）から設定を読み込み、検証する。
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{Port: getenv("PORT"), DatabaseURL: getenv("DATABASE_URL")}
	if cfg.Port == "" {
		cfg.Port = defaultPort
	}
	if p, err := strconv.Atoi(cfg.Port); err != nil || p < 1 || p > 65535 {
		return Config{}, fmt.Errorf("PORT must be 1-65535: %q", cfg.Port)
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}
