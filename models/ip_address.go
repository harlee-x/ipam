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

// ─────────────────────────────────────────────────────────────
// IP 状态机
//
// 5 种状态及其合法转换关系，所有业务操作（分配、锁定、释放、回收、
// 扫描、强制变更）都必须经过 CanTransition 校验，避免产生不一致的
// 状态跳转。转换矩阵中每个状态允许到达的目标集合（含自身表示保持现状）：
//
//	available ──allocate──▶ allocated ──reclaim/release──▶ available / used
//	    │  │                      │  │
//	    │  └──────scan──────▶ used │  └──────────lock────────▶ manual_locked
//	    │                          │
//	    └────────lock────────▶ manual_locked ──unlock──▶ available
//	occupied ──scan/allocate──▶ available / used / allocated
// ─────────────────────────────────────────────────────────────

// ipStatusTransitions 描述每个状态允许转换到的目标状态集合。
var ipStatusTransitions = map[IPStatus][]IPStatus{
	IPStatusAvailable:    {IPStatusAvailable, IPStatusAllocated, IPStatusManualLocked, IPStatusUsed, IPStatusOccupied},
	IPStatusUsed:         {IPStatusUsed, IPStatusAvailable, IPStatusAllocated, IPStatusOccupied},
	IPStatusAllocated:    {IPStatusAvailable, IPStatusUsed, IPStatusManualLocked, IPStatusOccupied},
	IPStatusManualLocked: {IPStatusManualLocked, IPStatusAvailable},
	IPStatusOccupied:     {IPStatusOccupied, IPStatusAvailable, IPStatusUsed},
}

// ipStatusText 各状态的中文描述。
var ipStatusText = map[IPStatus]string{
	IPStatusAvailable:    "可用",
	IPStatusUsed:         "已使用",
	IPStatusAllocated:    "已分配",
	IPStatusManualLocked: "手动锁定",
	IPStatusOccupied:     "已占用",
}

// AllIPStatuses 返回全部合法状态值（用于校验外部输入与枚举展示）。
func AllIPStatuses() []IPStatus {
	return []IPStatus{
		IPStatusAvailable,
		IPStatusUsed,
		IPStatusAllocated,
		IPStatusManualLocked,
		IPStatusOccupied,
	}
}

// IsValidStatus 判断给定字符串是否为合法状态。
func IsValidStatus(s string) bool {
	for _, st := range AllIPStatuses() {
		if string(st) == s {
			return true
		}
	}
	return false
}

// CanTransition 判断 IP 是否允许从 from 转换为 to。
func CanTransition(from, to IPStatus) bool {
	targets, ok := ipStatusTransitions[from]
	if !ok {
		return false
	}
	for _, t := range targets {
		if t == to {
			return true
		}
	}
	return false
}

// AllowedTransitions 返回某状态允许转换到的目标状态列表（副本）。
func AllowedTransitions(from IPStatus) []IPStatus {
	return append([]IPStatus(nil), ipStatusTransitions[from]...)
}

// StatusText 返回状态的中文描述，未知状态返回原始字符串。
func StatusText(s IPStatus) string {
	if t, ok := ipStatusText[s]; ok {
		return t
	}
	return string(s)
}
