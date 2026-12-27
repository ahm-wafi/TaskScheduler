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

// InvitationStatus represents the state of a workspace invitation
type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusDeclined InvitationStatus = "declined"
)

// WorkspaceInvitation is an invite from a workspace owner to an email address.
// The invited user becomes a member only after accepting it.
type WorkspaceInvitation struct {
	ID          string           `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	WorkspaceID string           `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Email       string           `json:"email" gorm:"not null;size:255;index"`
	InvitedByID string           `json:"invited_by_id" gorm:"type:uuid;not null"`
	Status      InvitationStatus `json:"status" gorm:"size:20;not null;default:'pending'"`
	ExpiresAt   time.Time        `json:"expires_at"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`

	// Relationships
	Workspace *Workspace `json:"workspace,omitempty" gorm:"foreignKey:WorkspaceID;references:ID;constraint:OnDelete:CASCADE"`
	InvitedBy *User      `json:"invited_by,omitempty" gorm:"foreignKey:InvitedByID;references:ID;constraint:OnDelete:CASCADE"`
}

// TableName specifies the table name for the WorkspaceInvitation model
func (WorkspaceInvitation) TableName() string {
	return "workspace_invitations"
}
