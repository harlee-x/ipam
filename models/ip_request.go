package models

import (
	"time"
)

type RequestStatus string

const (
	RequestStatusPending   RequestStatus = "pending"
	RequestStatusApproved  RequestStatus = "approved"
	RequestStatusRejected  RequestStatus = "rejected"
	RequestStatusCancelled RequestStatus = "cancelled"
)

type IPRequest struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	Username      string        `gorm:"not null" json:"username"`
	IPAddress     string        `gorm:"not null;index" json:"ip_address"`
	IPAddressID   uint          `json:"ip_address_id"`
	Description   string        `gorm:"not null" json:"description"`
	Status        RequestStatus `gorm:"default:'pending';index" json:"status"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	ReviewedBy    *string       `json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time    `json:"reviewed_at,omitempty"`
	ReviewComment *string       `json:"review_comment,omitempty"`
}

func (IPRequest) TableName() string {
	return "ip_requests"
}
