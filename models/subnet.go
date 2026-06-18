package models

import (
	"time"
)

type Subnet struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	CIDR        string      `gorm:"uniqueIndex;not null;column:cidr" json:"cidr"`
	Name        string      `gorm:"not null" json:"name"`
	Description string      `json:"description"`
	Enabled     bool        `gorm:"default:false" json:"enabled"`
	ExcludedIPs string      `gorm:"type:text" json:"excluded_ips"` // Store as comma-separated or range format
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	IPAddresses []IPAddress `gorm:"foreignKey:SubnetID" json:"ip_addresses,omitempty"`
}

func (Subnet) TableName() string {
	return "subnets"
}
