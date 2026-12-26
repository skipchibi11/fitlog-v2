// Package config は環境変数からサービスの設定を読み込む。
package config

import (
	"errors"
	"fmt"
	"strconv"
	"uuid"
)

const defaultPort = "8080"

type Config struct {
	Port        string
	DatabaseURL string
	// DevUserID は認証を導入するPhase 3まで、全記録の持ち主として使う（docs/adr/0006）。
	DevUserID uuid.UUID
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
	id, err := uuid.Parse(getenv("DEV_USER_ID"))
	if err != nil || id == uuid.Nil() {
		return Config{}, errors.New("DEV_USER_ID must be a non-nil UUID")
	}
	cfg.DevUserID = id
	return cfg, nil
}
