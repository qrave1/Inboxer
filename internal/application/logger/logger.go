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
	tintHandler := tint.NewHandler(os.Stdout, &tint.Options{
		Level: slog.LevelInfo,
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Key == "service" {
				return slog.Attr{}
			}

			return attr
		},
	})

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

	logger := slog.New(multi.Fanout(handlers...)).With(slog.String("service", "inboxer"))
	slog.SetDefault(logger)
}
