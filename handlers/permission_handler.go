package handlers

import (
	"fmt"
	"ipam/models"
	"ipam/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermissionHandler struct {
	permissionService *services.PermissionService
}

func NewPermissionHandler() *PermissionHandler {
	return &PermissionHandler{
		permissionService: services.NewPermissionService(),
	}
}

func (h *PermissionHandler) GetPermissions(c *gin.Context) {
	permissions, err := h.permissionService.GetAllPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, permissions)
}

func (h *PermissionHandler) GetPermissionByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid permission ID"})
		return
	}

	permission, err := h.permissionService.GetPermissionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "permission not found"})
		return
	}

	c.JSON(http.StatusOK, permission)
}

type AddPermissionToRoleRequest struct {
	RoleID       uint `json:"role_id" binding:"required"`
	PermissionID uint `json:"permission_id" binding:"required"`
}

func (h *PermissionHandler) AddPermissionToRole(c *gin.Context) {
	var req AddPermissionToRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get role and permission info for audit logging
	var role models.Role
	if err := models.DB.First(&role, req.RoleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}
	var permission models.Permission
	if err := models.DB.First(&permission, req.PermissionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "permission not found"})
		return
	}

	if err := h.permissionService.AddPermissionToRole(req.RoleID, req.PermissionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", role.Name)
	c.Set("audit_details", fmt.Sprintf("Added permission %s to role %s", permission.Name, role.Name))

	c.JSON(http.StatusOK, gin.H{"message": "permission added to role successfully"})
}

type RemovePermissionFromRoleRequest struct {
	RoleID       uint `json:"role_id" binding:"required"`
	PermissionID uint `json:"permission_id" binding:"required"`
}

func (h *PermissionHandler) RemovePermissionFromRole(c *gin.Context) {
	var req RemovePermissionFromRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get role and permission info for audit logging
	var role models.Role
	if err := models.DB.First(&role, req.RoleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}
	var permission models.Permission
	if err := models.DB.First(&permission, req.PermissionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "permission not found"})
		return
	}

	if err := h.permissionService.RemovePermissionFromRole(req.RoleID, req.PermissionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", role.Name)
	c.Set("audit_details", fmt.Sprintf("Removed permission %s from role %s", permission.Name, role.Name))

	c.JSON(http.StatusOK, gin.H{"message": "permission removed from role successfully"})
}

type SetRolePermissionsRequest struct {
	RoleID        uint   `json:"role_id" binding:"required"`
	PermissionIDs []uint `json:"permission_ids" binding:"required"`
}

func (h *PermissionHandler) SetRolePermissions(c *gin.Context) {
	var req SetRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get role info for audit logging
	var role models.Role
	if err := models.DB.First(&role, req.RoleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	if err := h.permissionService.SetRolePermissions(req.RoleID, req.PermissionIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", role.Name)
	c.Set("audit_details", fmt.Sprintf("Set %d permissions for role %s", len(req.PermissionIDs), role.Name))

	c.JSON(http.StatusOK, gin.H{"message": "role permissions updated successfully"})
}
