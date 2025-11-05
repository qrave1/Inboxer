package logger

import (
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
	multi "github.com/samber/slog-multi"
	slogtelegram "github.com/samber/slog-telegram/v2"

	"github.com/qrave1/Inboxer/internal/application/config"
)

func Setup(cfg *config.Config) {
	//stdoutHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})

	tintHandler := tint.NewHandler(os.Stdout, &tint.Options{Level: slog.LevelInfo})

	var handlers []slog.Handler
	handlers = append(handlers, tintHandler)

	if cfg.Logger.TelegramToken != "" && cfg.Logger.TelegramUser != "" {
		tgHandler := slogtelegram.Option{
			Level:    slog.LevelError,
			Token:    cfg.Logger.TelegramToken,
			Username: cfg.Logger.TelegramUser,
		}.NewTelegramHandler()

		handlers = append(handlers, tgHandler)
	}

	logger := slog.New(multi.Fanout(handlers...))
	slog.SetDefault(logger)
}
