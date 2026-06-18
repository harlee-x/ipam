package services

import (
	"fmt"
	"ipam/models"
	"time"
)

type RequestService struct{}

func NewRequestService() *RequestService {
	return &RequestService{}
}

// CreateIPRequest creates a new IP allocation request
func (s *RequestService) CreateIPRequest(username, reqIpAddress, description string) (*models.IPRequest, error) {
	// Check if IP exists and is available
	var ip models.IPAddress
	if err := models.DB.Where("ip = ?", reqIpAddress).First(&ip).Error; err != nil {
		return nil, fmt.Errorf("IP address not found")
	}

	// Check if IP is available or occupied
	if ip.Status != models.IPStatusAvailable && ip.Status != models.IPStatusUsed {
		return nil, fmt.Errorf("IP address is not available (current status: %s)", ip.Status)
	}

	// Check if subnet is enabled
	var subnet models.Subnet
	if err := models.DB.First(&subnet, ip.SubnetID).Error; err != nil {
		return nil, fmt.Errorf("subnet not found")
	}

	if !subnet.Enabled {
		return nil, fmt.Errorf("subnet is not enabled")
	}

	// Use transaction to ensure data consistency
	tx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 更新IP状态为已占用
	ip.Status = models.IPStatusOccupied
	if err := tx.Save(&ip).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update IP status: %v", err)
	}

	// Create request
	request := &models.IPRequest{
		Username:    username,
		IPAddress:   reqIpAddress,
		IPAddressID: ip.ID,
		Description: description,
		Status:      models.RequestStatusPending,
	}

	if err := tx.Create(request).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return request, nil
}

// GetPendingRequests retrieves all pending requests
func (s *RequestService) GetPendingRequests() ([]models.IPRequest, error) {
	var requests []models.IPRequest
	err := models.DB.Where("status = ?", models.RequestStatusPending).Find(&requests).Error
	return requests, err
}

// GetAllRequests retrieves all requests
func (s *RequestService) GetAllRequests() ([]models.IPRequest, error) {
	var requests []models.IPRequest
	err := models.DB.Order("created_at DESC").Find(&requests).Error
	return requests, err
}

// ApproveRequest approves an IP allocation request
func (s *RequestService) ApproveRequest(requestID uint, reviewer string, comment *string) (*models.IPRequest, error) {
	var request models.IPRequest
	if err := models.DB.First(&request, requestID).Error; err != nil {
		return nil, fmt.Errorf("request not found")
	}

	if request.Status != models.RequestStatusPending {
		return nil, fmt.Errorf("request is not in pending status")
	}

	// Check if IP is still available
	var ip models.IPAddress
	if err := models.DB.Where("ip = ?", request.IPAddress).First(&ip).Error; err != nil {
		return nil, fmt.Errorf("IP address not found")
	}

	if ip.Status != models.IPStatusOccupied {
		return nil, fmt.Errorf("IP address is no longer available")
	}

	// Use transaction to ensure data consistency
	tx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update request status
	now := time.Now()
	request.Status = models.RequestStatusApproved
	request.ReviewedBy = &reviewer
	request.ReviewedAt = &now
	request.ReviewComment = comment

	if err := tx.Save(&request).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update IP status
	ip.Status = models.IPStatusAllocated
	ip.RequestID = &request.ID
	if err := tx.Save(&ip).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &request, nil
}

// DeleteRequest deletes an IP allocation request
func (s *RequestService) DeleteRequest(requestID uint, username string) (*models.IPRequest, error) {
	var request models.IPRequest
	if err := models.DB.First(&request, requestID).Error; err != nil {
		return nil, fmt.Errorf("request not found")
	}

	if request.Status != models.RequestStatusPending {
		return nil, fmt.Errorf("only pending requests can be deleted")
	}

	// Check if the user is the owner of the request
	if request.Username != username {
		return nil, fmt.Errorf("you can only delete your own requests")
	}

	// Use transaction to ensure data consistency
	tx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update IP status to available before deleting
	var ip models.IPAddress
	if err := tx.Where("ip = ?", request.IPAddress).First(&ip).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	ip.Status = models.IPStatusAvailable
	if err := tx.Save(&ip).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Delete the request
	if err := tx.Delete(&request).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &request, nil
}

// RejectRequest rejects an IP allocation request
func (s *RequestService) RejectRequest(requestID uint, reviewer string, comment *string) (*models.IPRequest, error) {
	var request models.IPRequest
	if err := models.DB.First(&request, requestID).Error; err != nil {
		return nil, fmt.Errorf("request not found")
	}

	if request.Status != models.RequestStatusPending {
		return nil, fmt.Errorf("request is not in pending status")
	}

	// Use transaction to ensure data consistency
	tx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update request status
	now := time.Now()
	request.Status = models.RequestStatusRejected
	request.ReviewedBy = &reviewer
	request.ReviewedAt = &now
	request.ReviewComment = comment

	if err := tx.Save(&request).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update IP status to available
	var ip models.IPAddress
	if err := tx.Where("ip = ?", request.IPAddress).First(&ip).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	ip.Status = models.IPStatusAvailable
	if err := tx.Save(&ip).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &request, nil
}
