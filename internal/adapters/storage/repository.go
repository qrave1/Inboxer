package storage

import (
	"time"

	"github.com/qrave1/Inboxer/internal/models"
)

type InboxerRepository interface {
	SaveItem(item *models.InboxItem) error
	GetItem(id string) (*models.InboxItem, error)
	ListItems(userID int64, limit int) ([]*models.InboxItem, error)
	UpdateItem(item *models.InboxItem) error
	DeleteItem(id string) error

	SaveReminder(reminder *models.Reminder) error
	GetPendingReminders(before time.Time) ([]*models.Reminder, error)
	MarkTriggered(id string) error
}
