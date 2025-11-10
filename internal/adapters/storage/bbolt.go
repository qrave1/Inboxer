package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/qrave1/Inboxer/internal/models"
	"go.etcd.io/bbolt"
)

const (
	InboxBucketName     = "inbox"
	RemindersBucketName = "reminder"
)

var (
	ErrNotFound = errors.New("not found")
)

type Repository struct {
	db *bbolt.DB
}

func NewRepository(dbPath string) (*Repository, error) {
	db, err := bbolt.Open(dbPath, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, fmt.Errorf(" open database: %w", err)
	}

	repo := &Repository{db: db}

	if err := repo.initBuckets(); err != nil {
		db.Close()
		return nil, fmt.Errorf(" initialize buckets: %w", err)
	}

	return repo, nil
}

func (r *Repository) initBuckets() error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists([]byte(InboxBucketName)); err != nil {
			return fmt.Errorf(" create inbox bucket: %w", err)
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(RemindersBucketName)); err != nil {
			return fmt.Errorf(" create reminder bucket: %w", err)
		}
		return nil
	})
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) SaveItem(item *models.InboxItem) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		value, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf(" marshal item: %w", err)
		}

		key := []byte(item.ID)
		return bucket.Put(key, value)
	})
}

func (r *Repository) GetItem(id string) (*models.InboxItem, error) {
	var item *models.InboxItem
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		key := []byte(id)
		val := bucket.Get(key)
		if val == nil {
			return ErrNotFound
		}

		var i models.InboxItem
		if err := json.Unmarshal(val, &i); err != nil {
			return fmt.Errorf(" unmarshal item: %w", err)
		}
		item = &i
		return nil
	})

	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("item not found: %s", id)
	}

	return item, err
}

func (r *Repository) ListItems(userID int64, limit int) ([]*models.InboxItem, error) {
	var items []*models.InboxItem

	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		cursor := bucket.Cursor()
		key, val := cursor.Last()
		count := 0

		for key != nil && count < limit {
			var i models.InboxItem
			if err := json.Unmarshal(val, &i); err != nil {
				return fmt.Errorf(" unmarshal item: %w", err)
			}

			if i.UserID == userID {
				items = append(items, &i)
				count++
			}

			key, val = cursor.Prev()
		}

		return nil
	})

	return items, err
}

func (r *Repository) UpdateItem(item *models.InboxItem) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		key := []byte(item.ID)
		val := bucket.Get(key)
		if val == nil {
			return fmt.Errorf("item not found: %s", item.ID)
		}

		value, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf(" marshal item: %w", err)
		}

		return bucket.Put(key, value)
	})
}

func (r *Repository) DeleteItem(id string) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		key := []byte(id)
		val := bucket.Get(key)
		if val == nil {
			return ErrNotFound
		}

		return bucket.Delete(key)
	})
}

func (r *Repository) UpdateRemindAt(id string, remindAt time.Time) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(InboxBucketName))
		if bucket == nil {
			return fmt.Errorf("inbox bucket not found")
		}

		key := []byte(id)
		val := bucket.Get(key)
		if val == nil {
			return fmt.Errorf("item not found: %s", id)
		}

		var item models.InboxItem
		if err := json.Unmarshal(val, &item); err != nil {
			return fmt.Errorf(" unmarshal item: %w", err)
		}

		item.RemindAt = &remindAt
		updatedValue, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf(" marshal item: %w", err)
		}

		return bucket.Put(key, updatedValue)
	})
}


func (r *Repository) SaveReminder(reminder *models.Reminder) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(RemindersBucketName))
		if bucket == nil {
			return fmt.Errorf("reminder bucket not found")
		}

		value, err := json.Marshal(reminder)
		if err != nil {
			return fmt.Errorf(" marshal reminder: %w", err)
		}

		key := []byte(reminder.ID)
		return bucket.Put(key, value)
	})
}

func (r *Repository) GetPendingReminders(before time.Time) ([]*models.Reminder, error) {
	var reminders []*models.Reminder

	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(RemindersBucketName))
		if bucket == nil {
			return fmt.Errorf("reminder bucket not found")
		}

		cursor := bucket.Cursor()
		for key, val := cursor.First(); key != nil; key, val = cursor.Next() {
			var rem models.Reminder
			if err := json.Unmarshal(val, &rem); err != nil {
				return fmt.Errorf(" unmarshal reminder: %w", err)
			}

			if !rem.Triggered && (rem.RemindAt.Before(before) || rem.RemindAt.Equal(before)) {
				reminders = append(reminders, &rem)
			}
		}

		return nil
	})

	return reminders, err
}

func (r *Repository) MarkTriggered(id string) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(RemindersBucketName))
		if bucket == nil {
			return fmt.Errorf("reminder bucket not found")
		}

		key := []byte(id)
		val := bucket.Get(key)
		if val == nil {
			return fmt.Errorf("reminder not found: %s", id)
		}

		var rem models.Reminder
		if err := json.Unmarshal(val, &rem); err != nil {
			return fmt.Errorf(" unmarshal reminder: %w", err)
		}

		rem.Triggered = true
		updatedValue, err := json.Marshal(rem)
		if err != nil {
			return fmt.Errorf(" marshal reminder: %w", err)
		}

		return bucket.Put(key, updatedValue)
	})
}
