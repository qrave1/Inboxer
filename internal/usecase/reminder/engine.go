package reminder

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/qrave1/Inboxer/internal/adapters/storage"
	"github.com/qrave1/Inboxer/internal/application/clock"
	"github.com/qrave1/Inboxer/internal/models"
)

type NotificationSender interface {
	SendNotification(userID int64, message string) error
}

type Engine struct {
	repo     *storage.Repository
	sender   NotificationSender
	interval time.Duration
	clock    *clock.Clock
}

func NewEngine(repo *storage.Repository, sender NotificationSender, interval time.Duration, clock *clock.Clock) *Engine {
	return &Engine{
		repo:     repo,
		sender:   sender,
		interval: interval,
		clock:    clock,
	}
}

func (e *Engine) Start(ctx context.Context) error {
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	slog.Info("reminders engine started",
		slog.String("check_interval", e.interval.String()),
	)

	if err := e.checkReminders(ctx); err != nil {
		slog.Error("error checking reminders on startup",
			slog.String("error", err.Error()),
		)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("reminders engine stopped")
			return ctx.Err()
		case <-ticker.C:
			if err := e.checkReminders(ctx); err != nil {
				slog.Error("error checking reminders",
					slog.String("error", err.Error()),
				)
			}
		}
	}
}

func (e *Engine) checkReminders(ctx context.Context) error {
	now := e.clock.Now()
	reminders, err := e.repo.GetPendingReminders(now)
	if err != nil {
		return fmt.Errorf(" get pending reminder: %w", err)
	}

	for _, reminder := range reminders {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := e.processReminder(reminder); err != nil {
			slog.Error("error processing reminder",
				slog.String("reminder_id", reminder.ID),
				slog.String("inbox_item_id", reminder.InboxItemID),
				slog.Int64("user_id", reminder.UserID),
				slog.String("error", err.Error()),
			)
			continue
		}
	}

	return nil
}

func (e *Engine) processReminder(reminder *models.Reminder) error {
	item, err := e.repo.GetItem(reminder.InboxItemID)
	if err != nil {
		return fmt.Errorf(" get inbox item: %w", err)
	}

	message := fmt.Sprintf("🔔 Напоминание: %s", item.Text)
	if item.Category != "" {
		message += fmt.Sprintf("\n📁 Категория: %s", item.Category)
	}

	if err := e.sender.SendNotification(reminder.UserID, message); err != nil {
		return fmt.Errorf(" send notification: %w", err)
	}

	if err := e.repo.MarkTriggered(reminder.ID); err != nil {
		return fmt.Errorf(" mark reminder as triggered: %w", err)
	}

	slog.Info("reminder processed",
		slog.String("reminder_id", reminder.ID),
		slog.String("inbox_item_id", reminder.InboxItemID),
		slog.Int64("user_id", reminder.UserID),
		slog.String("category", item.Category),
	)
	return nil
}
