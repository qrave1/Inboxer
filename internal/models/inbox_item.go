package models

import "time"

type InboxItem struct {
	ID        string     `json:"id"`
	UserID    int64      `json:"user_id"`
	Text      string     `json:"text"`
	Category  string     `json:"category"`
	CreatedAt time.Time  `json:"created_at"`
	RemindAt  *time.Time `json:"remind_at,omitempty"`
	Status    string     `json:"status"`
}
