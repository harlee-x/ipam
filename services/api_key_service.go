package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"ipam/models"
	"time"
)

type APIKeyService struct{}

func NewAPIKeyService() *APIKeyService {
	return &APIKeyService{}
}

func (s *APIKeyService) GenerateAccessKey() string {
	b := make([]byte, 16)
	rand.Read(b)
	return "ak_" + hex.EncodeToString(b)
}

func (s *APIKeyService) GenerateSecretKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "sk_" + hex.EncodeToString(b)
}

func (s *APIKeyService) CreateAPIKey(roleID uint, name string, expiresInDays int) (*models.APIKey, error) {
	accessKey := s.GenerateAccessKey()
	secretKey := s.GenerateSecretKey()

	var expiresAt *time.Time
	if expiresInDays > 0 {
		expiry := time.Now().AddDate(0, 0, expiresInDays)
		expiresAt = &expiry
	}

	apiKey := &models.APIKey{
		RoleID:    &roleID,
		AccessKey: accessKey,
		SecretKey: secretKey,
		Name:      name,
		IsActive:  true,
		ExpiresAt: expiresAt,
	}

	if err := models.DB.Create(apiKey).Error; err != nil {
		return nil, err
	}

	return apiKey, nil
}

func (s *APIKeyService) GetAPIKeysByRoleID(roleID uint) ([]models.APIKey, error) {
	var apiKeys []models.APIKey
	err := models.DB.Preload("Role").Where("role_id = ?", roleID).Order("created_at DESC").Find(&apiKeys).Error
	return apiKeys, err
}

func (s *APIKeyService) GetAllAPIKeys() ([]models.APIKey, error) {
	var apiKeys []models.APIKey
	err := models.DB.Preload("Role").Order("created_at DESC").Find(&apiKeys).Error
	return apiKeys, err
}

func (s *APIKeyService) GetAPIKeyByID(id uint) (*models.APIKey, error) {
	var apiKey models.APIKey
	err := models.DB.Preload("Role").First(&apiKey, id).Error
	return &apiKey, err
}

func (s *APIKeyService) GetAPIKeyByAccessKey(accessKey string) (*models.APIKey, error) {
	var apiKey models.APIKey
	err := models.DB.Preload("Role").Where("access_key = ?", accessKey).First(&apiKey).Error
	return &apiKey, err
}

func (s *APIKeyService) UpdateAPIKey(id uint, roleID *uint, isActive *bool, expiresInDays *int) (*models.APIKey, error) {
	// 准备更新数据
	updateData := models.APIKey{}

	if roleID != nil {
		// 验证角色存在
		var role models.Role
		if err := models.DB.First(&role, *roleID).Error; err != nil {
			return nil, fmt.Errorf("role not found: %w", err)
		}
		updateData.RoleID = roleID
	}

	if isActive != nil {
		updateData.IsActive = *isActive
	}

	if expiresInDays != nil {
		if *expiresInDays > 0 {
			expiry := time.Now().AddDate(0, 0, *expiresInDays)
			updateData.ExpiresAt = &expiry
		} else if *expiresInDays == 0 {
			updateData.ExpiresAt = nil
		}
	}

	// 执行更新
	result := models.DB.Debug().Model(&models.APIKey{}).Where("id = ?", id).Updates(updateData)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("API key not found")
	}

	// 查询并返回更新后的数据
	var apiKey models.APIKey
	if err := models.DB.Preload("Role").First(&apiKey, id).Error; err != nil {
		return nil, err
	}

	return &apiKey, nil
}

func (s *APIKeyService) DeleteAPIKey(id uint) error {
	if err := models.DB.Delete(&models.APIKey{}, id).Error; err != nil {
		return err
	}
	return nil
}

func (s *APIKeyService) ValidateAPIKey(accessKey string) (*models.APIKey, error) {
	apiKey, err := s.GetAPIKeyByAccessKey(accessKey)
	if err != nil {
		return nil, err
	}

	if !apiKey.IsActive {
		return nil, fmt.Errorf("API key is inactive")
	}

	if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
		return nil, fmt.Errorf("API key has expired")
	}

	return apiKey, nil
}
