package middleware

import (
	"ipam/models"
	"ipam/pkg/logging"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || strings.HasPrefix(c.Request.URL.Path, "/api/audit") {
			c.Next()
			return
		}

		user, userExists := GetCurrentUser(c)
		apiKey, apiKeyExists := GetCurrentAPIKey(c)

		if !userExists && !apiKeyExists {
			c.Next()
			return
		}

		action := getActionFromMethod(c.Request.Method)
		resource := getResourceFromPath(c.Request.URL.Path)

		auditLog := &models.AuditLog{
			IPAddress: c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Action:    action,
			Resource:  resource,
		}

		if apiKeyExists {
			auditLog.AccessKey = apiKey.AccessKey
			auditLog.Username = "api_key:" + apiKey.Name
			logging.Debug("Audit log for API Key",
				zap.String("action", string(action)),
				zap.String("resource", resource),
				zap.Uint("api_key_id", apiKey.ID))
		} else if userExists {
			auditLog.Username = user.Username
			logging.Debug("Audit log for user",
				zap.String("action", string(action)),
				zap.String("resource", resource),
				zap.Uint("user_id", user.ID),
				zap.String("username", user.Username))
		}

		c.Set("audit_log", auditLog)

		c.Next()

		saveAuditLog(c, auditLog)
	}
}

func getActionFromMethod(method string) models.AuditAction {
	switch method {
	case "POST":
		return models.AuditActionCreate
	case "PUT", "PATCH":
		return models.AuditActionUpdate
	case "DELETE":
		return models.AuditActionDelete
	default:
		return ""
	}
}

func getResourceFromPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 3 {
		return strings.TrimSuffix(parts[2], "s")
	}
	return "unknown"
}

func saveAuditLog(c *gin.Context, auditLog *models.AuditLog) {
	if name, exists := c.Get("resource_name"); exists {
		if nameStr, ok := name.(string); ok {
			auditLog.ResourceName = nameStr
		}
	}

	if details, exists := c.Get("audit_details"); exists {
		if detailsStr, ok := details.(string); ok {
			auditLog.Details = detailsStr
		}
	}

	if action, exists := c.Get("audit_action"); exists {
		if actionStr, ok := action.(string); ok {
			auditLog.Action = models.AuditAction(actionStr)
		}
	}

	if err := models.DB.Create(auditLog).Error; err != nil {
		logging.Warn("Failed to save audit log", zap.Error(err))
	} else {
		logging.Debug("Audit log saved successfully", zap.Uint("log_id", auditLog.ID))
	}
}
