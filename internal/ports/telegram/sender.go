package telegram

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

type NotificationSender struct {
	bot *tgbotapi.BotAPI
}

func NewNotificationSender(bot *tgbotapi.BotAPI) *NotificationSender {
	return &NotificationSender{bot: bot}
}

func (ns *NotificationSender) SendNotification(userID int64, message string) error {
	msg := tgbotapi.NewMessage(userID, message)
	_, err := ns.bot.Send(msg)
	return err
}
