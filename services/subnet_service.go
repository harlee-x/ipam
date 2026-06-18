package services

import (
	"fmt"
	"ipam/models"
	"ipam/utils"
	"log"
)

type SubnetService struct{}

func NewSubnetService() *SubnetService {
	return &SubnetService{}
}

// CreateSubnet creates a new subnet and generates all IP addresses
func (s *SubnetService) CreateSubnet(cidr, name, description string, enabled bool, excludedIPs string) (*models.Subnet, error) {
	// Check if subnet already exists
	var existingSubnet models.Subnet
	result := models.DB.Where("cidr = ?", cidr).First(&existingSubnet)
	if result.Error == nil {
		return nil, fmt.Errorf("subnet with CIDR %s already exists", cidr)
	}

	// Create subnet first
	subnet := &models.Subnet{
		CIDR:        cidr,
		Name:        name,
		Description: description,
		Enabled:     enabled,
		ExcludedIPs: excludedIPs,
	}

	if err := models.DB.Create(subnet).Error; err != nil {
		return nil, fmt.Errorf("failed to create subnet: %w", err)
	}

	// Generate IP addresses
	ips, err := utils.GenerateIPsFromCIDR(cidr)
	if err != nil {
		// Rollback subnet creation if IP generation fails
		models.DB.Delete(subnet)
		return nil, fmt.Errorf("failed to generate IPs from CIDR: %w", err)
	}

	// Get prefix length
	prefixString, err := utils.GetPrefixAsString(cidr)
	if err != nil {
		return nil, fmt.Errorf("failed to get prefix length: %w", err)
	}

	// Parse excluded IPs
	excludedSet := utils.ParseExcludedIPs(excludedIPs)

	// Create IP addresses in batch, skipping excluded ones
	for _, ip := range ips {
		// Skip excluded IPs
		if excludedSet[ip] {
			log.Printf("Skipping excluded IP: %s", ip)
			continue
		}

		ipAddress := &models.IPAddress{
			SubnetID: subnet.ID,
			IP:       fmt.Sprintf("%s/%s", ip, prefixString),
			Status:   models.IPStatusAvailable,
		}
		if err := models.DB.Create(ipAddress).Error; err != nil {
			log.Printf("Failed to create IP address %s: %v", ip, err)
		}
	}

	return subnet, nil
}

// GetSubnets retrieves all subnets
func (s *SubnetService) GetSubnets() ([]models.Subnet, error) {
	var subnets []models.Subnet
	err := models.DB.Find(&subnets).Error
	return subnets, err
}

// GetSubnetByID retrieves a subnet by ID
func (s *SubnetService) GetSubnetByID(id uint) (*models.Subnet, error) {
	var subnet models.Subnet
	err := models.DB.Preload("IPAddresses").First(&subnet, id).Error
	if err != nil {
		return nil, err
	}
	return &subnet, nil
}

// UpdateSubnetEnabled updates the enabled status of a subnet
func (s *SubnetService) UpdateSubnetEnabled(id uint, enabled bool) (*models.Subnet, error) {
	var subnet models.Subnet
	if err := models.DB.First(&subnet, id).Error; err != nil {
		return nil, err
	}

	subnet.Enabled = enabled
	if err := models.DB.Save(&subnet).Error; err != nil {
		return nil, err
	}

	return &subnet, nil
}

// DeleteSubnet deletes a subnet
func (s *SubnetService) DeleteSubnet(id uint) error {
	// Get subnet info for audit log before deletion
	var subnet models.Subnet
	if err := models.DB.First(&subnet, id).Error; err != nil {
		return err
	}

	// Delete associated IP addresses first
	if err := models.DB.Where("subnet_id = ?", id).Delete(&models.IPAddress{}).Error; err != nil {
		return err
	}
	// Delete subnet
	if err := models.DB.Delete(&models.Subnet{}, id).Error; err != nil {
		return err
	}

	return nil
}
