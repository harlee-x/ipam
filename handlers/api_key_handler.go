package handlers

import (
	"fmt"
	"ipam/models"
	"ipam/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type APIKeyHandler struct {
	apiKeyService *services.APIKeyService
}

func NewAPIKeyHandler() *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: services.NewAPIKeyService(),
	}
}

type CreateAPIKeyRequest struct {
	RoleID        uint   `json:"role_id"`
	Name          string `json:"name" binding:"required"`
	ExpiresInDays int    `json:"expires_in_days"`
	RoleName      string `json:"role_name" binding:"required"` // 用于支持通过角色名称创建
}

func (h *APIKeyHandler) CreateAPIKey(c *gin.Context) {
	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果 RoleID 为0，尝试通过角色名称查找角色
	roleID := req.RoleID
	if roleID == 0 && req.RoleName != "" {
		var role models.Role
		if err := models.DB.Where("name = ?", req.RoleName).First(&role).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "role not found: " + req.RoleName})
			return
		}
		roleID = role.ID
	}

	if roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role_id is required"})
		return
	}

	apiKey, err := h.apiKeyService.CreateAPIKey(roleID, req.Name, req.ExpiresInDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", apiKey.Name)
	c.Set("audit_details", fmt.Sprintf("Created API key %s", apiKey.Name))

	c.JSON(http.StatusCreated, apiKey)
}

func (h *APIKeyHandler) GetAPIKeys(c *gin.Context) {
	apiKeys, err := h.apiKeyService.GetAllAPIKeys()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, apiKeys)
}

func (h *APIKeyHandler) GetAPIKeyByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid API key ID"})
		return
	}

	apiKey, err := h.apiKeyService.GetAPIKeyByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
		return
	}

	c.JSON(http.StatusOK, apiKey)
}

type UpdateAPIKeyRequest struct {
	Name          *string `json:"name"`
	RoleID        *uint   `json:"role_id"`
	RoleName      *string `json:"role_name"`
	IsActive      *bool   `json:"is_active"`
	ExpiresInDays *int    `json:"expires_in_days"`
}

func (h *APIKeyHandler) UpdateAPIKey(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid API key ID"})
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果提供了 RoleName 而没有 RoleID，尝试通过名称查找角色
	var roleID *uint
	if req.RoleID != nil {
		roleID = req.RoleID
	} else if req.RoleName != nil {
		var role models.Role
		if err := models.DB.Where("name = ?", *req.RoleName).First(&role).Error; err == nil {
			roleID = &role.ID
		}
	}

	apiKey, err := h.apiKeyService.UpdateAPIKey(uint(id), roleID, req.IsActive, req.ExpiresInDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	roleName := ""
	if req.RoleName != nil {
		roleName = *req.RoleName
	}

	expiresAt := 0
	if req.ExpiresInDays != nil {
		expiresAt = *req.ExpiresInDays
	}

	// Set resource name for audit logging
	c.Set("resource_name", apiKey.Name)
	c.Set("audit_details", fmt.Sprintf("Updated API key %s, role_name: %s, is_active: %s, expires_in_days: %d", apiKey.Name, roleName, strconv.FormatBool(*req.IsActive), expiresAt))

	c.JSON(http.StatusOK, apiKey)
}

func (h *APIKeyHandler) DeleteAPIKey(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid API key ID"})
		return
	}

	// Get API key info before deletion for audit logging
	apiKey, err := h.apiKeyService.GetAPIKeyByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
		return
	}

	if err := h.apiKeyService.DeleteAPIKey(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", apiKey.Name)
	c.Set("audit_details", fmt.Sprintf("Deleted API key %s", apiKey.Name))

	c.JSON(http.StatusOK, gin.H{"message": "API key deleted successfully"})
}
