package models

import "time"

type APIKey struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	RoleID    *uint      `gorm:"index" json:"role_id"`
	AccessKey string     `gorm:"uniqueIndex;not null" json:"access_key"`
	SecretKey string     `gorm:"not null" json:"secret_key"`
	Name      string     `gorm:"not null" json:"name"`
	IsActive  bool       `gorm:"default:true" json:"is_active"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Role      Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (APIKey) TableName() string {
	return "api_keys"
}
