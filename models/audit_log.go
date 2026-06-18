package models

import (
	"time"
)

type AuditAction string

const (
	AuditActionCreate  AuditAction = "create"
	AuditActionLogout  AuditAction = "logout"
	AuditActionApprove AuditAction = "approve"
	AuditActionReject  AuditAction = "reject"
	AuditActionCancel  AuditAction = "cancel"
	AuditActionUpdate  AuditAction = "update"
	AuditActionDelete  AuditAction = "delete"
)

type AuditLog struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	Username     string      `gorm:"index" json:"username"` // 冗余字段，存储用户名
	AccessKey    string      `gorm:"index" json:"access_key"`
	Action       AuditAction `gorm:"not null;index" json:"action"`
	Resource     string      `gorm:"not null;index" json:"resource"` // e.g., "subnet", "ip_address", "request"
	ResourceName string      `gorm:"type:text" json:"resource_name"` // 冗余字段，存储资源名称
	Details      string      `gorm:"type:text" json:"details"`       // JSON string of changes
	IPAddress    string      `json:"ip_address"`
	UserAgent    string      `json:"user_agent"`
	CreatedAt    time.Time   `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
