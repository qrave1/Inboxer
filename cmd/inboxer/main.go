package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/qrave1/Inboxer/internal/adapters/storage"
	"github.com/qrave1/Inboxer/internal/application/clock"
	"github.com/qrave1/Inboxer/internal/ports/http"
	"github.com/qrave1/Inboxer/internal/ports/telegram"
	"github.com/qrave1/Inboxer/internal/usecase/reminder"
	"github.com/qrave1/Inboxer/internal/usecase/rule"

	"github.com/qrave1/Inboxer/internal/application/config"
	"github.com/qrave1/Inboxer/internal/application/logger"
	"github.com/qrave1/Inboxer/internal/usecase"
)

func main() {
	ctx, shutdown := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer shutdown()

	cfg, err := config.Load()
	if err != nil {
		slog.Error(" load config",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	logger.Setup(cfg)

	dbPath := cfg.Database.Path
	if dbPath == "" {
		dbPath = "data/inboxer.db"
	} else if dbPath[len(dbPath)-1] == '/' {
		dbPath = dbPath + "inboxer.db"
	}

	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		slog.Error(" create db directory",
			slog.String("path", dbDir),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	repo, err := storage.NewRepository(dbPath)
	if err != nil {
		slog.Error(" create repository",
			slog.String("path", dbPath),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}
	defer func() {
		if err := repo.Close(); err != nil {
			slog.Error(" close repository",
				slog.String("error", err.Error()),
			)
		}
	}()

	appClock := clock.New(cfg.Timezone.Offset)

	ruleEngine, err := rule.NewEngine(appClock)
	if err != nil {
		slog.Error(" create rule engine",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	b, err := tgbotapi.NewBotAPI(cfg.Bot.TelegramToken)
	if err != nil {
		slog.Error(" create telegram",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	slog.Info("telegram authorized",
		slog.String("username", b.Self.UserName),
		slog.Int64("bot_id", b.Self.ID),
	)

	inboxUseCase := usecase.NewInboxUseCase(repo, appClock)
	httpServer := http.NewServer(cfg, inboxUseCase)

	botHandler, err := telegram.NewHandler(cfg, b, inboxUseCase, repo, ruleEngine)
	if err != nil {
		slog.Error(" create telegram handler",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	notificationSender := telegram.NewNotificationSender(b)

	remindersEngine := reminder.NewEngine(repo, notificationSender, cfg.Reminders.Interval, appClock)

	go func() {
		if err := remindersEngine.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("reminders engine error",
				slog.String("error", err.Error()),
			)
		}
	}()

	go func() {
		if err := botHandler.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("telegram handler error",
				slog.String("error", err.Error()),
			)
		}
	}()

	go func() {
		if err := httpServer.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("HTTP server error",
				slog.String("error", err.Error()),
			)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdown()

	slog.Info("service stopped")
}
