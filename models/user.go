package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleAdmin      UserRole = "role_admin"
	RoleManagement UserRole = "role_management"
	RoleUser       UserRole = "role_user"
)

type User struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Username      string    `gorm:"uniqueIndex;not null" json:"username"`
	PreferredName string    `json:"preferred_name"`
	Email         *string   `json:"email,omitempty"`
	Roles         []Role    `gorm:"many2many:user_roles;" json:"roles"`
	RoleNames     []string  `gorm:"-" json:"role_names,omitempty"` // For JSON serialization
	Password      string    `json:"-"`                             // For local auth
	KeycloakID    string    `gorm:"uniqueIndex;default:null" json:"keycloak_id,omitempty"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

// HasRole checks if user has a specific role
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r.Name == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if user has any of the specified roles
func (u *User) HasAnyRole(roles ...string) bool {
	for _, userRole := range u.Roles {
		for _, requiredRole := range roles {
			if userRole.Name == requiredRole {
				return true
			}
		}
	}
	return false
}

// GetRoleNames returns the role names as a string array
func (u *User) GetRoleNames() []string {
	names := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		names[i] = role.Name
	}
	return names
}

// AfterFind hook to populate RoleNames after fetching from database
func (u *User) AfterFind(tx *gorm.DB) error {
	u.RoleNames = u.GetRoleNames()
	return nil
}
