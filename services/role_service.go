package services

import (
	"fmt"
	"ipam/models"
)

type RoleService struct{}

func NewRoleService() *RoleService {
	return &RoleService{}
}

// GetRoles retrieves all roles
func (s *RoleService) GetRoles() ([]models.Role, error) {
	var roles []models.Role
	err := models.DB.Preload("Permissions").Find(&roles).Error
	return roles, err
}

// GetRoleByID retrieves a role by ID
func (s *RoleService) GetRoleByID(id uint) (*models.Role, error) {
	var role models.Role
	err := models.DB.Preload("Permissions").First(&role, id).Error
	return &role, err
}

// CreateRole creates a new role
func (s *RoleService) CreateRole(name, description string) (*models.Role, error) {
	// Check if role already exists
	var existingRole models.Role
	result := models.DB.Where("name = ?", name).First(&existingRole)
	if result.Error == nil {
		return nil, fmt.Errorf("role already exists")
	}

	role := &models.Role{
		Name:        name,
		Description: description,
	}

	if err := models.DB.Create(role).Error; err != nil {
		return nil, err
	}

	return role, nil
}

// UpdateRole updates a role
func (s *RoleService) UpdateRole(id uint, name, description string) (*models.Role, error) {
	var role models.Role
	if err := models.DB.First(&role, id).Error; err != nil {
		return nil, err
	}

	// Check if new name conflicts with existing role
	if name != role.Name {
		var existingRole models.Role
		result := models.DB.Where("name = ? AND id != ?", name, id).First(&existingRole)
		if result.Error == nil {
			return nil, fmt.Errorf("role name already exists")
		}
	}

	role.Name = name
	role.Description = description

	if err := models.DB.Save(&role).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

// DeleteRole deletes a role
func (s *RoleService) DeleteRole(id uint) error {
	// Check if role is being used by any users
	var userCount int64
	models.DB.Table("user_roles").Where("role_id = ?", id).Count(&userCount)
	if userCount > 0 {
		return fmt.Errorf("cannot delete role that is assigned to users")
	}

	// system role cannot be deleted
	var role models.Role
	if err := models.DB.First(&role, id).Error; err != nil {
		return err
	}
	if role.Type == "system" {
		return fmt.Errorf("cannot delete system role")
	}

	if err := models.DB.Delete(&models.Role{}, id).Error; err != nil {
		return err
	}

	return nil
}
