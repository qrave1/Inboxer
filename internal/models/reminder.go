package models

import "time"

type Reminder struct {
	ID          string    `json:"id"`
	InboxItemID string    `json:"inbox_item_id"`
	UserID      int64     `json:"user_id"`
	RemindAt    time.Time `json:"remind_at"`
	Triggered   bool      `json:"triggered"`
}
