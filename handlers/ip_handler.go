package handlers

import (
	"fmt"
	"ipam/config"
	"ipam/middleware"
	"ipam/models"
	"ipam/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type IPHandler struct {
	ipService *services.IPService
}

func NewIPHandler(cfg *config.Config) *IPHandler {
	return &IPHandler{
		ipService: services.NewIPServiceWithConcurrency(cfg.GetScanConcurrency()),
	}
}

func (h *IPHandler) GetAvailableIPs(c *gin.Context) {
	subnetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subnet ID"})
		return
	}

	ips, err := h.ipService.GetAvailableIPs(uint(subnetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ips)
}

func (h *IPHandler) GetIPsBySubnet(c *gin.Context) {
	subnetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subnet ID"})
		return
	}

	ips, err := h.ipService.GetIPsBySubnet(uint(subnetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ips)
}

func (h *IPHandler) StartAsyncScan(c *gin.Context) {
	subnetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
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

	scanProgress := services.GetScanProgressService()

	existingScan := scanProgress.GetRunningProgressBySubnet(uint(subnetID))
	if existingScan != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "扫描任务正在进行中，请等待完成"})
		return
	}

	scanProgress.CleanupCompleted(uint(subnetID))

	ips, err := h.ipService.GetIPsBySubnet(uint(subnetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	total := len(ips)
	taskID := scanProgress.StartScan(uint(subnetID), total)

	go func() {
		h.ipService.ScanSubnetAsync(uint(subnetID), taskID)
	}()

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("subnet_%d", subnetID))
	c.Set("audit_details", fmt.Sprintf("Started async scan for subnet %d", subnetID))

	c.JSON(http.StatusOK, gin.H{
		"task_id":   taskID,
		"subnet_id": subnetID,
		"total":     total,
		"status":    "started",
	})
}

func (h *IPHandler) GetScanProgress(c *gin.Context) {
	taskIDStr := c.Param("taskId")
	taskID, err := strconv.ParseUint(taskIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	scanProgress := services.GetScanProgressService()
	progress, err := scanProgress.GetProgress(uint(taskID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scan task not found"})
		return
	}

	percent := 0
	if progress.Total > 0 {
		percent = (progress.Scanned * 100) / progress.Total
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id":      taskID,
		"subnet_id":    progress.SubnetID,
		"total":        progress.Total,
		"scanned":      progress.Scanned,
		"percent":      percent,
		"status":       progress.Status,
		"occupied_ips": progress.OccupiedIPs,
		"error":        progress.Error,
	})
}

func (h *IPHandler) ScanSubnetForOccupiedIPs(c *gin.Context) {
	subnetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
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

	occupiedIPs, err := h.ipService.ScanSubnetForOccupiedIPs(uint(subnetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("subnet_%d", subnetID))
	c.Set("audit_details", fmt.Sprintf("Scanned subnet %d, found %d occupied IPs", subnetID, len(occupiedIPs)))

	c.JSON(http.StatusOK, gin.H{
		"message":      "Scan completed",
		"occupied_ips": occupiedIPs,
	})
}

func (h *IPHandler) ManuallyLockIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	if err := h.ipService.ManuallyLockIP(uint(ipID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("ip_%d", ipID))
	c.Set("audit_details", fmt.Sprintf("Locked IP %d", ipID))

	c.JSON(http.StatusOK, gin.H{"message": "IP locked successfully"})
}

func (h *IPHandler) UnlockIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	if err := h.ipService.UnlockIP(uint(ipID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("ip_%d", ipID))
	c.Set("audit_details", fmt.Sprintf("Unlocked IP %d", ipID))

	c.JSON(http.StatusOK, gin.H{"message": "IP unlocked successfully"})
}

func (h *IPHandler) ScanSingleIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	ip, err := h.ipService.ScanSingleIP(uint(ipID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", ip.IP)
	c.Set("audit_details", fmt.Sprintf("Scanned IP %s, status: %s", ip.IP, ip.Status))

	c.JSON(http.StatusOK, ip)
}

func (h *IPHandler) GetIPByID(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	ip, err := h.ipService.GetIPByID(uint(ipID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "IP not found"})
		return
	}

	c.JSON(http.StatusOK, ip)
}

func (h *IPHandler) ReclaimIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	if err := h.ipService.ReclaimIP(uint(ipID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("ip_%d", ipID))
	c.Set("audit_details", fmt.Sprintf("Reclaimed IP %d", ipID))

	c.JSON(http.StatusOK, gin.H{"message": "IP reclaimed successfully"})
}

// ReleaseIP 释放已分配的 IP，并按连通性归位为 used / available
func (h *IPHandler) ReleaseIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	ip, err := h.ipService.ReleaseIP(uint(ipID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Set("resource_name", ip.IP)
	c.Set("audit_details", fmt.Sprintf("Released IP %s, status: %s", ip.IP, ip.Status))

	c.JSON(http.StatusOK, ip)
}

// UpdateIPStatus 直接变更 IP 状态（需要 ip:update_status 权限，默认仅管理员拥有）
func (h *IPHandler) UpdateIPStatus(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	var req struct {
		Status models.IPStatus `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	ip, err := h.ipService.UpdateIPStatus(uint(ipID), req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Set("resource_name", ip.IP)
	c.Set("audit_details", fmt.Sprintf("Updated IP %s status to %s", ip.IP, ip.Status))

	c.JSON(http.StatusOK, ip)
}

// AllocateIP allocates an IP address
func (h *IPHandler) AllocateIP(c *gin.Context) {
	ipID, err := strconv.ParseUint(c.Param("ip_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP ID"})
		return
	}

	_, userExists := middleware.GetCurrentUser(c)
	_, apiKeyExists := middleware.GetCurrentAPIKey(c)
	if !userExists && !apiKeyExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	// 分配IP
	if err := h.ipService.AllocateIP(uint(ipID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set resource name for audit logging
	c.Set("resource_name", fmt.Sprintf("ip_%d", ipID))
	c.Set("audit_details", fmt.Sprintf("Allocated IP %d", ipID))

	c.JSON(http.StatusOK, gin.H{"message": "IP allocated successfully"})
}
