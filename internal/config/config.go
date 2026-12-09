// Package config loads the bot configuration from environment variables.
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	BotToken  string
	ChatID    string
	SearchURL *url.URL
	SeenFile  string
	// SettingsFile sits next to SeenFile and holds filter changes made
	// through the bot; they override SearchURL.
	SettingsFile string
	// WebAppURL is the filters Mini App page; nil disables it.
	WebAppURL *url.URL
	MaxPages  int
	// Each poll waits a random duration in [PollMin, PollMax).
	PollMin time.Duration
	PollMax time.Duration
}

func Load() (Config, error) {
	var cfg Config
	var err error

	if cfg.BotToken, err = required("BOT_TOKEN"); err != nil {
		return Config{}, err
	}
	if cfg.ChatID, err = required("CHAT_ID"); err != nil {
		return Config{}, err
	}
	if cfg.SeenFile, err = required("SEEN_FILE_PATH"); err != nil {
		return Config{}, err
	}
	cfg.SettingsFile = filepath.Join(filepath.Dir(cfg.SeenFile), "settings.json")

	if raw := os.Getenv("WEBAPP_URL"); raw != "" {
		if cfg.WebAppURL, err = url.Parse(raw); err != nil {
			return Config{}, fmt.Errorf("WEBAPP_URL: %w", err)
		}
		if cfg.WebAppURL.Scheme != "https" {
			return Config{}, fmt.Errorf("WEBAPP_URL must be https (Telegram requirement)")
		}
	}

	rawURL, err := required("AJAX_URL")
	if err != nil {
		return Config{}, err
	}
	if cfg.SearchURL, err = url.Parse(rawURL); err != nil {
		return Config{}, fmt.Errorf("AJAX_URL: %w", err)
	}

	if cfg.MaxPages, err = intOr("MAX_PAGES", 1); err != nil {
		return Config{}, err
	}
	if cfg.MaxPages < 1 {
		return Config{}, fmt.Errorf("MAX_PAGES must be >= 1")
	}

	if cfg.PollMin, err = durationOr("POLL_INTERVAL_MIN", 5*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.PollMax, err = durationOr("POLL_INTERVAL_MAX", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.PollMin <= 0 || cfg.PollMax <= cfg.PollMin {
		return Config{}, fmt.Errorf("need 0 < POLL_INTERVAL_MIN < POLL_INTERVAL_MAX")
	}

	return cfg, nil
}

func required(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("%s is not set", key)
	}
	return v, nil
}

func intOr(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}

func durationOr(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}
