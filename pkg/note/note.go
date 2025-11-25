package note

import "time"

type ReminderType string

const (
	None      ReminderType = "none"
	OnDueDate ReminderType = "on_due_date"
	Daily     ReminderType = "daily"
	Weekly    ReminderType = "weekly"
)

type Note struct {
	ID           int
	Title        string
	Content      string
	Link         string
	DueDate      time.Time
	ReminderType ReminderType
	CategoryID   int
	Labels       []string
	CreatedAt    time.Time
}
