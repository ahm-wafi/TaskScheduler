package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	FirstName    string    `json:"first_name" gorm:"not null;size:50"`
	LastName     string    `json:"last_name" gorm:"not null;size:50"`
	Email        string    `json:"email" gorm:"not null;uniqueIndex;size:255"`
	PasswordHash string    `json:"-" gorm:"not null;size:255"` // never sent in API responses
	PhoneNumber  *string   `json:"phone_number" gorm:"size:20"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Relationships
	Workspaces      []Workspace `json:"workspaces,omitempty" gorm:"many2many:workspace_members;"`
	OwnedWorkspaces []Workspace `json:"owned_workspaces,omitempty" gorm:"foreignKey:OwnerID"`
}

// TableName specifies the table name for the User model
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook to generate UUID if not set
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		// Rely on database default gen_random_uuid()
		u.ID = "gen_random_uuid()"
	}
	return nil
}
