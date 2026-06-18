package middleware

import (
	"errors"
	"fmt"
	"ipam/models"
	"ipam/pkg/logging"
	"ipam/services"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.GetHeader("X-Auth-Token")
		}

		if token == "" {
			accessKey := c.GetHeader("AccessKey")
			secretKey := c.GetHeader("SecretKey")
			if accessKey != "" && secretKey != "" {
				logging.Debug("Attempting API Key authentication", zap.String("access_key_prefix", accessKey[:min(8, len(accessKey))]+"..."))
				apiKey, err := validateAPIKey(accessKey, secretKey)
				if err != nil {
					logging.Warn("API Key authentication failed", zap.Error(err))
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
					c.Abort()
					return
				}
				logging.Info("API Key authentication successful",
					zap.Uint("api_key_id", apiKey.ID),
					zap.String("role", apiKey.Role.Name))
				c.Set("api_key", apiKey)
				c.Set("api_key_id", apiKey.ID)
				c.Set("role", apiKey.Role)
				if apiKey.RoleID != nil {
					c.Set("role_id", *apiKey.RoleID)
				}
				c.Set("role_name", apiKey.Role.Name)
				c.Next()
				return
			}

			logging.Warn("No authentication credentials provided", zap.String("path", c.Request.URL.Path))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")
		logging.Debug("Attempting JWT authentication", zap.String("token_prefix", token[:min(10, len(token))]+"..."))

		user, err := validateToken(token)
		if err != nil {
			logging.Warn("JWT authentication failed", zap.Error(err))
			if errors.Is(err, jwt.ErrTokenExpired) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token expired"})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			}
			c.Abort()
			return
		}

		logging.Debug("JWT authentication successful",
			zap.Uint("user_id", user.ID),
			zap.String("username", user.Username))
		c.Set("user", user)
		c.Set("user_id", user.ID)
		c.Set("roles", user.RoleNames)
		c.Next()
	}
}

func validateToken(token string) (*models.User, error) {
	logging.Debug("Validating JWT token")
	claims, err := services.ValidateJWTToken(token)
	if err != nil {
		logging.Warn("Failed to validate JWT token", zap.Error(err))
		return nil, err
	}

	var user models.User
	if err := models.DB.Preload("Roles").Preload("Roles.Permissions").First(&user, claims.UserID).Error; err != nil {
		logging.Warn("Failed to find user from token", zap.Uint("user_id", claims.UserID), zap.Error(err))
		return nil, err
	}

	return &user, nil
}

func validateAPIKey(accessKey, secretKey string) (*models.APIKey, error) {
	var apiKey models.APIKey
	err := models.DB.Preload("Role").Preload("Role.Permissions").Where("access_key = ? AND secret_key = ?", accessKey, secretKey).First(&apiKey).Error
	if err != nil {
		logging.Warn("API key not found in database", zap.Error(err))
		return nil, fmt.Errorf("invalid API key")
	}

	if !apiKey.IsActive {
		logging.Warn("API key is inactive", zap.Uint("api_key_id", apiKey.ID))
		return nil, fmt.Errorf("API key is inactive")
	}

	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		logging.Warn("API key has expired", zap.Uint("api_key_id", apiKey.ID), zap.Time("expires_at", *apiKey.ExpiresAt))
		return nil, fmt.Errorf("API key has expired")
	}

	return &apiKey, nil
}

func GetCurrentUser(c *gin.Context) (*models.User, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	u, ok := user.(*models.User)
	return u, ok
}

func GetCurrentAPIKey(c *gin.Context) (*models.APIKey, bool) {
	apiKey, exists := c.Get("api_key")
	if !exists {
		return nil, false
	}

	k, ok := apiKey.(*models.APIKey)
	return k, ok
}

func GetCurrentRole(c *gin.Context) (*models.Role, bool) {
	role, exists := c.Get("role")
	if !exists {
		return nil, false
	}

	r, ok := role.(*models.Role)
	return r, ok
}

func RequirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		logging.Debug("Checking permission",
			zap.String("resource", resource),
			zap.String("action", action),
			zap.String("path", c.Request.URL.Path))

		apiKey, apiKeyExists := GetCurrentAPIKey(c)
		user, userExists := GetCurrentUser(c)

		if apiKeyExists {
			hasPermission := false
			for _, perm := range apiKey.Role.Permissions {
				if perm.Resource == resource && perm.Action == action {
					hasPermission = true
					break
				}
			}
			if !hasPermission {
				logging.Warn("API Key permission denied",
					zap.Uint("api_key_id", apiKey.ID),
					zap.String("resource", resource),
					zap.String("action", action))
				c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
				c.Set("audit_details", fmt.Sprintf("API Key permission denied for %s %s", resource, action))
				c.Abort()
				return
			}
			logging.Debug("API Key permission granted",
				zap.Uint("api_key_id", apiKey.ID),
				zap.String("resource", resource),
				zap.String("action", action))
			c.Next()
			return
		}

		if userExists {
			if user.HasRole(string(models.RoleAdmin)) {
				logging.Debug("Admin user permission granted", zap.String("username", user.Username))
				c.Next()
				return
			}
			hasPermission := false
			for _, role := range user.Roles {
				for _, perm := range role.Permissions {
					if perm.Resource == resource && perm.Action == action {
						hasPermission = true
						break
					}
				}
				if hasPermission {
					break
				}
			}
			if !hasPermission {
				logging.Warn("User permission denied",
					zap.Uint("user_id", user.ID),
					zap.String("username", user.Username),
					zap.String("resource", resource),
					zap.String("action", action))
				c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
				c.Set("audit_details", fmt.Sprintf("User permission denied for %s %s", resource, action))
				c.Abort()
				return
			}
			logging.Debug("User permission granted",
				zap.Uint("user_id", user.ID),
				zap.String("username", user.Username),
				zap.String("resource", resource),
				zap.String("action", action))
			c.Next()
			return
		}

		logging.Warn("No authentication context for permission check", zap.String("path", c.Request.URL.Path))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		c.Abort()
	}
}
