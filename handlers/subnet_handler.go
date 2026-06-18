package handlers

import (
	"fmt"
	"ipam/middleware"
	"ipam/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SubnetHandler struct {
	subnetService *services.SubnetService
}

func NewSubnetHandler() *SubnetHandler {
	return &SubnetHandler{
		subnetService: services.NewSubnetService(),
	}
}

type CreateSubnetRequest struct {
	CIDR        string `json:"cidr" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	ExcludedIPs string `json:"excluded_ips"`
}

type UpdateSubnetEnabledRequest struct {
	// Enabled bool `json:"enabled" binding:"required"`
	Enabled bool `json:"enabled"`
}

// CreateSubnet creates a new subnet
func (h *SubnetHandler) CreateSubnet(c *gin.Context) {
	var req CreateSubnetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	subnet, err := h.subnetService.CreateSubnet(req.CIDR, req.Name, req.Description, req.Enabled, req.ExcludedIPs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", subnet.CIDR)
	c.Set("audit_details", fmt.Sprintf("Created subnet %s", subnet.CIDR))

	c.JSON(http.StatusCreated, subnet)
}

// GetSubnets retrieves all subnets
func (h *SubnetHandler) GetSubnets(c *gin.Context) {
	subnets, err := h.subnetService.GetSubnets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, subnets)
}

// GetSubnetByID retrieves a subnet by ID
func (h *SubnetHandler) GetSubnetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subnet ID"})
		return
	}

	subnet, err := h.subnetService.GetSubnetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subnet not found"})
		return
	}

	c.JSON(http.StatusOK, subnet)
}

// UpdateSubnetEnabled updates the enabled status of a subnet
func (h *SubnetHandler) UpdateSubnetEnabled(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subnet ID"})
		return
	}

	var req UpdateSubnetEnabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	subnet, err := h.subnetService.UpdateSubnetEnabled(uint(id), req.Enabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", subnet.CIDR)
	c.Set("audit_details", fmt.Sprintf("Updated subnet %s enabled=%v", subnet.CIDR, req.Enabled))

	c.JSON(http.StatusOK, subnet)
}

// DeleteSubnet deletes a subnet
func (h *SubnetHandler) DeleteSubnet(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subnet ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	// Get subnet info before deletion for audit logging
	subnet, err := h.subnetService.GetSubnetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subnet not found"})
		return
	}

	if err := h.subnetService.DeleteSubnet(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", subnet.CIDR)
	c.Set("audit_details", fmt.Sprintf("Deleted subnet %s", subnet.CIDR))

	c.JSON(http.StatusNoContent, nil)
}
