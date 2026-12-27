package migrate

import (
	"backend/internal/app/rest_api/models"
	"fmt"
	"log"

	"gorm.io/gorm"
)

// Migrate runs all database migrations
func Migrate(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Create enum types first
	if err := createEnums(db); err != nil {
		return err
	}

	// Then migrate models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Workspace{},
		&models.Event{},
		&models.WorkspaceInvitation{},
	); err != nil {
		return err
	}

	// Update foreign key constraints to include CASCADE
	if err := updateConstraints(db); err != nil {
		return err
	}

	return uniquePendingInvitations(db)
}

// uniquePendingInvitations allows only one pending invitation per workspace and email.
// Duplicates left over from before the index existed are removed, keeping the newest.
func uniquePendingInvitations(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM workspace_invitations a USING workspace_invitations b
			WHERE a.status = 'pending' AND b.status = 'pending'
			AND a.workspace_id = b.workspace_id AND a.email = b.email
			AND (a.created_at, a.id) < (b.created_at, b.id)`).Error; err != nil {
			return err
		}
		return tx.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS uq_workspace_invitations_pending
			ON workspace_invitations (workspace_id, email) WHERE status = 'pending'`).Error
	})
}

// createEnums creates custom enum types for PostgreSQL
func createEnums(db *gorm.DB) error {
	log.Println("Creating enum types...")

	// Create event_type_enum
	if err := db.Exec("DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'event_type_enum') THEN CREATE TYPE event_type_enum AS ENUM('task', 'meeting'); END IF; END $$").Error; err != nil {
		return err
	}

	// Create event_status_enum
	if err := db.Exec("DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'event_status_enum') THEN CREATE TYPE event_status_enum AS ENUM('ongoing', 'completed'); END IF; END $$").Error; err != nil {
		return err
	}

	return nil
}

// updateConstraints updates foreign key constraints to include CASCADE
func updateConstraints(db *gorm.DB) error {
	log.Println("Updating foreign key constraints for CASCADE...")

	// Drop existing constraints if they exist
	constraints := []struct {
		name  string
		table string
	}{
		{"fk_events_workspace", "events"},
		{"fk_workspace_members_workspace", "workspace_members"},
		{"fk_workspace_members_user", "workspace_members"},
	}

	for _, constraint := range constraints {
		db.Exec(fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT IF EXISTS %s", constraint.table, constraint.name))
	}

	// Recreate constraints with CASCADE
	// Events -> Workspace (should NOT have cascade)
	if err := db.Exec("ALTER TABLE events ADD CONSTRAINT fk_events_workspace FOREIGN KEY (workspace_id) REFERENCES workspaces(id)").Error; err != nil {
		log.Printf("Warning: Failed to create events constraint: %v", err)
	}

	// Workspace_members -> Workspace (should have cascade)
	if err := db.Exec("ALTER TABLE workspace_members ADD CONSTRAINT fk_workspace_members_workspace FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE").Error; err != nil {
		log.Printf("Warning: Failed to create workspace_members constraint: %v", err)
	}

	// Workspace_members -> User (should have cascade when user is deleted)
	if err := db.Exec("ALTER TABLE workspace_members ADD CONSTRAINT fk_workspace_members_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE").Error; err != nil {
		log.Printf("Warning: Failed to create workspace_members user constraint: %v", err)
	}

	return nil
}
