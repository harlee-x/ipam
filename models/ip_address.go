package models

import (
	"time"
)

type IPStatus string

const (
	IPStatusAvailable    IPStatus = "available"     // 可用
	IPStatusOccupied     IPStatus = "occupied"      // 占用
	IPStatusAllocated    IPStatus = "allocated"     // 已分配
	IPStatusUsed         IPStatus = "used"          // 已使用
	IPStatusManualLocked IPStatus = "manual_locked" // 手动锁定
)

type IPAddress struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	SubnetID      uint       `gorm:"not null;index" json:"subnet_id"`
	IP            string     `gorm:"not null;index" json:"ip"`
	Status        IPStatus   `gorm:"default:'available';index" json:"status"`
	RequestID     *uint      `json:"request_id,omitempty"`
	LastScannedAt *time.Time `json:"last_scanned_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Subnet  Subnet     `gorm:"foreignKey:SubnetID" json:"subnet,omitempty"`
	Request *IPRequest `gorm:"foreignKey:RequestID" json:"request,omitempty"`
}

func (IPAddress) TableName() string {
	return "ip_addresses"
}
