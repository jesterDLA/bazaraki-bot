package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"bazaraki-bot/internal/bazaraki"
	"bazaraki-bot/internal/config"
	"bazaraki-bot/internal/store"
	"bazaraki-bot/internal/telegram"
	"bazaraki-bot/internal/watcher"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	seen, err := store.LoadSeen(cfg.SeenFile)
	if err != nil {
		return err
	}

	settings, err := store.LoadSettings(cfg.SettingsFile)
	if err != nil {
		return err
	}
	search := cfg.SearchURL
	if settings.SearchURL != "" {
		if search, err = url.Parse(settings.SearchURL); err != nil {
			return fmt.Errorf("%s: search_url: %w", cfg.SettingsFile, err)
		}
		slog.Info("using search from settings file; delete it to use AJAX_URL", "file", cfg.SettingsFile)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	w := watcher.New(watcher.Options{
		Ads:       bazaraki.NewClient(cfg.MaxPages),
		Telegram:  telegram.NewClient(cfg.BotToken, cfg.ChatID),
		Seen:      seen,
		Settings:  settings,
		SearchURL: search,
		WebAppURL: cfg.WebAppURL,
		PollMin:   cfg.PollMin,
		PollMax:   cfg.PollMax,
	})
	return w.Run(ctx)
}
