package handlers

import (
	"fmt"
	"ipam/middleware"
	"ipam/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RequestHandler struct {
	requestService *services.RequestService
}

func NewRequestHandler() *RequestHandler {
	return &RequestHandler{
		requestService: services.NewRequestService(),
	}
}

type CreateIPRequestRequest struct {
	IPAddress   string `json:"ip_address" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type ReviewRequestRequest struct {
	Comment *string `json:"comment"`
}

// getAuthInfo gets authentication info from either JWT or API key
func getAuthInfo(c *gin.Context) (username string, userID uint, authenticated bool) {
	// First try JWT
	if user, exists := middleware.GetCurrentUser(c); exists {
		return user.Username, user.ID, true
	}

	// Then try API key
	if apiKey, exists := middleware.GetCurrentAPIKey(c); exists {
		// For API key, use "api_key_<id>" as username and api key ID as user ID
		return "api_key_" + strconv.FormatUint(uint64(apiKey.ID), 10), apiKey.ID, true
	}

	return "", 0, false
}

// CreateIPRequest creates a new IP allocation request
func (h *RequestHandler) CreateIPRequest(c *gin.Context) {
	var req CreateIPRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _, authenticated := getAuthInfo(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	request, err := h.requestService.CreateIPRequest(username, req.IPAddress, req.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", request.IPAddress)
	c.Set("audit_details", fmt.Sprintf("Created IP request for %s", request.IPAddress))

	c.JSON(http.StatusCreated, request)
}

// GetPendingRequests retrieves all pending requests
func (h *RequestHandler) GetPendingRequests(c *gin.Context) {
	requests, err := h.requestService.GetPendingRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, requests)
}

// GetAllRequests retrieves all requests
func (h *RequestHandler) GetAllRequests(c *gin.Context) {
	requests, err := h.requestService.GetAllRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, requests)
}

// ApproveRequest approves an IP allocation request
func (h *RequestHandler) ApproveRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request ID"})
		return
	}

	var req ReviewRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _, authenticated := getAuthInfo(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	request, err := h.requestService.ApproveRequest(uint(requestID), username, req.Comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("audit_action", "approve")
	c.Set("resource_name", request.IPAddress)
	c.Set("audit_details", fmt.Sprintf("Approved IP request for %s", request.IPAddress))

	c.JSON(http.StatusOK, request)
}

// DeleteRequest deletes an IP allocation request
func (h *RequestHandler) DeleteRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request ID"})
		return
	}

	username, _, authenticated := getAuthInfo(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	request, err := h.requestService.DeleteRequest(uint(requestID), username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("audit_action", "cancel")
	c.Set("resource_name", request.IPAddress)
	c.Set("audit_details", fmt.Sprintf("Canceled IP request for %s", request.IPAddress))

	c.JSON(http.StatusOK, request)
}

// RejectRequest rejects an IP allocation request
func (h *RequestHandler) RejectRequest(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request ID"})
		return
	}

	var req ReviewRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	username, _, authenticated := getAuthInfo(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	request, err := h.requestService.RejectRequest(uint(requestID), username, req.Comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("audit_action", "reject")
	c.Set("resource_name", request.IPAddress)
	c.Set("audit_details", fmt.Sprintf("Rejected IP request for %s", request.IPAddress))

	c.JSON(http.StatusOK, request)
}
