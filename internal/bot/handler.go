package bot

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/qrave1/Inboxer/internal/application/config"
	"github.com/qrave1/Inboxer/internal/models"
	"github.com/qrave1/Inboxer/internal/rule"
	"github.com/qrave1/Inboxer/internal/storage"
)

type Handler struct {
	bot        *tgbotapi.BotAPI
	repo       *storage.Repository
	ruleEngine *rule.Engine

	isWhitelist func(int64) bool
}

func NewHandler(
	cfg *config.Config,
	bot *tgbotapi.BotAPI,
	repo *storage.Repository,
	ruleEngine *rule.Engine,
) (*Handler, error) {
	return &Handler{
		bot:         bot,
		repo:        repo,
		ruleEngine:  ruleEngine,
		isWhitelist: WhitelistFunc(cfg.Bot.Whitelist),
	}, nil
}

func (h *Handler) Start(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := h.bot.GetUpdatesChan(u)

	slog.Info("bot handler started")

	for {
		select {
		case <-ctx.Done():
			slog.Info("bot handler stopped")
			return ctx.Err()
		case update := <-updates:
			if err := h.handleUpdate(update); err != nil {
				slog.Error("error handling update",
					slog.String("error", err.Error()),
				)
			}
		}
	}
}

func (h *Handler) handleUpdate(update tgbotapi.Update) error {
	if !h.isWhitelist(update.Message.Chat.ID) {
		return h.sendMessage(update.Message.Chat.ID, "🔴Запрещено🔴")
	}

	if update.Message == nil {
		return nil
	}

	msg := update.Message

	if msg.IsCommand() {
		return h.handleCommand(msg)
	}

	return h.handleMessage(msg)
}

func (h *Handler) handleCommand(msg *tgbotapi.Message) error {
	command := msg.Command()
	userID := msg.From.ID

	switch command {
	case "start", "help":
		text := `Привет! Я Inboxer - бот для управления вашими задачами.

Я принимаю текстовые сообщения и автоматически классифицирую их по правилам.

Команды:
/list - показать последние 10 записей inbox
/help - показать эту справку

Просто отправьте мне сообщение, и я сохраню его в inbox!`
		return h.sendMessage(userID, text)

	case "list":
		return h.handleListCommand(userID)

	default:
		return h.sendMessage(userID, "Неизвестная команда. Используйте /help для справки.")
	}
}

func (h *Handler) handleMessage(msg *tgbotapi.Message) error {
	text := msg.Text
	userID := msg.From.ID

	if text == "" {
		return h.sendMessage(userID, "Пожалуйста, отправьте текстовое сообщение.")
	}

	item := &models.InboxItem{
		ID:        uuid.New().String(),
		UserID:    userID,
		Text:      text,
		CreatedAt: time.Now(),
		Status:    "active",
	}

	result := h.ruleEngine.Process(text)
	item.Category = result.Category
	item.RemindAt = result.RemindAt

	if err := h.repo.SaveItem(item); err != nil {
		return fmt.Errorf(" save item: %w", err)
	}

	if result.RemindAt != nil {
		reminder := &models.Reminder{
			ID:          uuid.New().String(),
			InboxItemID: item.ID,
			UserID:      userID,
			RemindAt:    *result.RemindAt,
			Triggered:   false,
		}

		if err := h.repo.SaveReminder(reminder); err != nil {
			slog.Warn(" save reminder",
				slog.String("reminder_id", reminder.ID),
				slog.String("inbox_item_id", reminder.InboxItemID),
				slog.Int64("user_id", userID),
				slog.String("error", err.Error()),
			)
		} else {
			confirmMsg := fmt.Sprintf(
				"✅ Сообщение сохранено!\n\nКатегория: %s\nНапоминание: %s",
				item.Category,
				result.RemindAt.Format("15:04 02.01.2006"),
			)
			return h.sendMessage(userID, confirmMsg)
		}
	}

	confirmMsg := fmt.Sprintf("✅ Сообщение сохранено!\n\nКатегория: %s", item.Category)
	return h.sendMessage(userID, confirmMsg)
}

func (h *Handler) handleListCommand(userID int64) error {
	items, err := h.repo.ListItems(userID, 10)
	if err != nil {
		return fmt.Errorf(" list items: %w", err)
	}

	if len(items) == 0 {
		return h.sendMessage(userID, "Inbox пуст.")
	}

	text := "📋 Последние 10 записей:\n\n"
	for i, item := range items {
		text += fmt.Sprintf("%d. %s\n", i+1, item.Text)
		text += fmt.Sprintf("   Категория: %s\n", item.Category)
		text += fmt.Sprintf("   Создано: %s\n", item.CreatedAt.Format("15:04 02.01.2006"))
		if item.RemindAt != nil {
			text += fmt.Sprintf("   Напоминание: %s\n", item.RemindAt.Format("15:04 02.01.2006"))
		}
		text += "\n"
	}

	return h.sendMessage(userID, text)
}

func (h *Handler) sendMessage(userID int64, text string) error {
	msg := tgbotapi.NewMessage(userID, text)
	_, err := h.bot.Send(msg)
	return err
}
