package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/qrave1/Inboxer/internal/application/config"
	"github.com/qrave1/Inboxer/internal/usecase"
)

type Server struct {
	echo *echo.Echo
	cfg  *config.Config
}

func NewServer(cfg *config.Config, useCase *usecase.InboxUseCase) *Server {
	e := Router(cfg, useCase)

	return &Server{
		echo: e,
		cfg:  cfg,
	}
}

func (s *Server) Start(ctx context.Context) error {
	slog.Info("HTTP server starting",
		slog.String("addr", s.cfg.HTTP.Address),
	)

	// Создаем HTTP сервер с настройками таймаутов
	httpServer := &http.Server{
		Addr:         s.cfg.HTTP.Address,
		Handler:      s.echo,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем graceful shutdown в отдельной горутине
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.echo.Shutdown(shutdownCtx); err != nil {
			slog.Error("error shutting down HTTP server",
				slog.String("error", err.Error()),
			)
		}
	}()

	// Запускаем сервер
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve: %w", err)
	}

	slog.Info("HTTP server stopped")
	return nil
}
