package models

import (
	"time"
)

type Permission struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"`
	Description string    `json:"description"`
	Resource    string    `gorm:"not null;index" json:"resource"`
	Action      string    `gorm:"not null;index" json:"action"`
	Roles       []Role    `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Permission) TableName() string {
	return "permissions"
}

type RolePermission struct {
	RoleID       uint       `gorm:"primaryKey" json:"role_id"`
	PermissionID uint       `gorm:"primaryKey" json:"permission_id"`
	Role         Role       `gorm:"foreignKey:RoleID" json:"-"`
	Permission   Permission `gorm:"foreignKey:PermissionID" json:"-"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}

const (
	ResourceUsers       = "users"
	ResourceRoles       = "roles"
	ResourcePermissions = "permissions"
	ResourceAPIKeys     = "api_keys"
	ResourceSubnets     = "subnets"
	ResourceIPs         = "ips"
	ResourceRequests    = "requests"
	ResourceAudit       = "audit"
)

const (
	ActionCreate   = "create"
	ActionRead     = "read"
	ActionUpdate   = "update"
	ActionDelete   = "delete"
	ActionApprove  = "approve"
	ActionReject   = "reject"
	ActionLock     = "lock"
	ActionUnlock   = "unlock"
	ActionScan        = "scan"
	ActionReclaim     = "reclaim"
	ActionAllocate    = "allocate"
	ActionUpdateStatus = "update_status" // 直接变更 IP 状态，仅管理员
)
