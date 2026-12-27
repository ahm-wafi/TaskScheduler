package models

import (
	"time"

	"gorm.io/gorm"
)

// EventType represents the type of event
type EventType string

const (
	EventTypeTask    EventType = "task"
	EventTypeMeeting EventType = "meeting"
)

// EventStatus represents the status of event
type EventStatus string

const (
	EventStatusOngoing   EventStatus = "ongoing"
	EventStatusCompleted EventStatus = "completed"
)

// Event represents an event in the system
type Event struct {
	ID              string      `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	WorkspaceID     string      `json:"workspace_id" gorm:"type:uuid;not null"`
	Title           string      `json:"title" gorm:"not null"`
	Description     *string     `json:"description" gorm:"type:text"`
	StartTime       *time.Time  `json:"start_time"`
	EndTime         *time.Time  `json:"end_time"`
	DurationSeconds *int        `json:"duration_seconds" gorm:"check:duration_seconds >= 0"`
	EventType       EventType   `json:"event_type" gorm:"type:event_type_enum;not null"`
	Status          EventStatus `json:"status" gorm:"type:event_status_enum;default:'ongoing'"`
	Color           *string     `json:"color" gorm:"type:varchar(7)"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`

	// Relationships
	Workspace Workspace `json:"workspace,omitempty" gorm:"foreignKey:WorkspaceID;references:ID"`
}

// TableName specifies the table name for the Event model
func (Event) TableName() string {
	return "events"
}

// BeforeCreate hook to generate UUID if not set
func (e *Event) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		// You can use uuid_generate_v4() from PostgreSQL or generate here
		// For now, we'll rely on the database default
	}
	return nil
}
