package models

import (
	"time"

	"gorm.io/gorm"
)

// Workspace represents a workspace in the system
type Workspace struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string    `json:"name" gorm:"not null;size:255"`
	OwnerID   string    `json:"owner_id" gorm:"type:uuid;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Owner   User    `json:"owner,omitempty" gorm:"foreignKey:OwnerID;references:ID"`
	Events  []Event `json:"events,omitempty" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
	Members []User  `json:"members,omitempty" gorm:"many2many:workspace_members;constraint:OnDelete:CASCADE"`
}

// TableName specifies the table name for the Workspace model
func (Workspace) TableName() string {
	return "workspaces"
}

// BeforeCreate hook to generate UUID if not set
func (w *Workspace) BeforeCreate(tx *gorm.DB) error {
	if w.ID == "" {
		// Rely on database default gen_random_uuid()
	}
	return nil
}
