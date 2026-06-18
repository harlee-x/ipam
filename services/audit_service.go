package services

import (
	"ipam/models"
)

// AuditService handles audit log operations
type AuditService struct{}

func NewAuditService() *AuditService {
	return &AuditService{}
}

// AddAuditLog creates an audit log entry
func (s *AuditService) AddAuditLog(action, details, resource string, resourceName string, username string, ipAddress string, userAgent string) error {
	auditLog := &models.AuditLog{
		Action:       models.AuditAction(action),
		Details:      details,
		Resource:     resource,
		ResourceName: resourceName,
		Username:     username,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	return models.DB.Create(auditLog).Error
}
