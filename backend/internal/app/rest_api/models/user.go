package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID                         string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	FirstName                  string    `json:"first_name" gorm:"not null;size:50"`
	LastName                   string    `json:"last_name" gorm:"not null;size:50"`
	Email                      string    `json:"email" gorm:"not null;uniqueIndex;size:255"`
	PasswordHash               string    `json:"-" gorm:"not null;size:255"`
	IsEmailVerified            bool      `json:"is_email_verified" gorm:"default:false"`
	EmailVerificationToken     string    `json:"-" gorm:"size:255"`
	EmailVerificationExpiresAt time.Time `json:"-"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`

	// Relationships
	Workspaces      []Workspace `json:"workspaces,omitempty" gorm:"many2many:workspace_members;constraint:OnDelete:CASCADE"`
	OwnedWorkspaces []Workspace `json:"owned_workspaces,omitempty" gorm:"foreignKey:OwnerID"`
}

// TableName specifies the table name for the User model
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook to generate UUID if not set
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
