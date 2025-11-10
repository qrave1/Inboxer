package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Bot struct {
		TelegramToken string  `env:"BOT_TELEGRAM_TOKEN,required"`
		Whitelist     []int64 `env:"BOT_WHITELIST" envSeparator:","`
	}

	Database struct {
		Path string `env:"DATABASE_PATH" envDefault:"data/"`
	}

	Reminders struct {
		Interval time.Duration `env:"REMINDERS_INTERVAL" envDefault:"30s"`
	}

	HTTP struct {
		Address     string `env:"HTTP_ADDRESS" envDefault:":3000"`
		CORSAllowed string `env:"HTTP_CORS_ALLOWED" envDefault:"*"`
		CORSDevMode bool   `env:"HTTP_CORS_DEV_MODE" envDefault:"false"`
	}

	Timezone struct {
		Offset int `env:"TIMEZONE_OFFSET" envDefault:"3"`
	}

	Logger struct {
		TelegramToken string `env:"LOGGER_TELEGRAM_TOKEN"`
		TelegramUser  string `env:"LOGGER_TELEGRAM_USER"`
	}
}

func Load() (*Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, err
	}

	if !cfg.HTTP.CORSDevMode {
		if cfg.HTTP.CORSAllowed == "*" {
			return nil, fmt.Errorf("insecure cors allowed: %s", cfg.HTTP.CORSAllowed)
		}
	}

	return &cfg, nil
}
