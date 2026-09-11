package services

import (
	"fmt"
	"ipam/models"
	"ipam/pkg/logging"

	"go.uber.org/zap"
)

type PermissionService struct{}

func NewPermissionService() *PermissionService {
	return &PermissionService{}
}

// contains checks if a string is present in a slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (s *PermissionService) GetAllPermissions() ([]models.Permission, error) {
	logging.Debug("Fetching all permissions from database")
	var permissions []models.Permission
	err := models.DB.Find(&permissions).Error
	if err != nil {
		logging.Error("Failed to fetch permissions", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch permissions: %w", err)
	}
	logging.Info("Successfully fetched permissions", zap.Int("count", len(permissions)))
	return permissions, nil
}

func (s *PermissionService) GetPermissionByID(id uint) (*models.Permission, error) {
	logging.Debug("Fetching permission by ID", zap.Uint("id", id))
	var permission models.Permission
	err := models.DB.First(&permission, id).Error
	if err != nil {
		logging.Error("Failed to fetch permission", zap.Uint("id", id), zap.Error(err))
		return nil, fmt.Errorf("permission not found with ID %d: %w", id, err)
	}
	logging.Info("Successfully fetched permission",
		zap.String("name", permission.Name),
		zap.String("resource", permission.Resource),
		zap.String("action", permission.Action))
	return &permission, nil
}

func (s *PermissionService) CreatePermission(name, description, resource, action string) (*models.Permission, error) {
	logging.Debug("Creating new permission",
		zap.String("name", name),
		zap.String("resource", resource),
		zap.String("action", action))

	if name == "" {
		logging.Error("Permission name cannot be empty")
		return nil, fmt.Errorf("permission name cannot be empty")
	}
	if resource == "" {
		logging.Error("Permission resource cannot be empty")
		return nil, fmt.Errorf("permission resource cannot be empty")
	}
	if action == "" {
		logging.Error("Permission action cannot be empty")
		return nil, fmt.Errorf("permission action cannot be empty")
	}

	permission := &models.Permission{
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
	}

	if err := models.DB.Create(permission).Error; err != nil {
		logging.Error("Failed to create permission", zap.String("name", name), zap.Error(err))
		return nil, fmt.Errorf("failed to create permission %s: %w", name, err)
	}

	logging.Info("Successfully created permission",
		zap.String("name", permission.Name),
		zap.Uint("id", permission.ID))
	return permission, nil
}

func (s *PermissionService) AddPermissionToRole(roleID, permissionID uint) error {
	logging.Debug("Adding permission to role",
		zap.Uint("roleID", roleID),
		zap.Uint("permissionID", permissionID))

	var role models.Role
	if err := models.DB.First(&role, roleID).Error; err != nil {
		logging.Error("Role not found", zap.Uint("roleID", roleID), zap.Error(err))
		return fmt.Errorf("role not found with ID %d: %w", roleID, err)
	}

	var permission models.Permission
	if err := models.DB.First(&permission, permissionID).Error; err != nil {
		logging.Error("Permission not found", zap.Uint("permissionID", permissionID), zap.Error(err))
		return fmt.Errorf("permission not found with ID %d: %w", permissionID, err)
	}

	if err := models.DB.Model(&role).Association("Permissions").Append(&permission); err != nil {
		logging.Error("Failed to add permission to role",
			zap.Uint("roleID", roleID),
			zap.Uint("permissionID", permissionID),
			zap.Error(err))
		return fmt.Errorf("failed to add permission %d to role %d: %w", permissionID, roleID, err)
	}

	logging.Info("Successfully added permission to role",
		zap.Uint("permissionID", permissionID),
		zap.String("permissionName", permission.Name),
		zap.Uint("roleID", roleID),
		zap.String("roleName", role.Name))
	return nil
}

func (s *PermissionService) RemovePermissionFromRole(roleID, permissionID uint) error {
	logging.Debug("Removing permission from role",
		zap.Uint("roleID", roleID),
		zap.Uint("permissionID", permissionID))

	var role models.Role
	if err := models.DB.First(&role, roleID).Error; err != nil {
		logging.Error("Role not found", zap.Uint("roleID", roleID), zap.Error(err))
		return fmt.Errorf("role not found with ID %d: %w", roleID, err)
	}

	var permission models.Permission
	if err := models.DB.First(&permission, permissionID).Error; err != nil {
		logging.Error("Permission not found", zap.Uint("permissionID", permissionID), zap.Error(err))
		return fmt.Errorf("permission not found with ID %d: %w", permissionID, err)
	}

	if err := models.DB.Model(&role).Association("Permissions").Delete(&permission); err != nil {
		logging.Error("Failed to remove permission from role",
			zap.Uint("roleID", roleID),
			zap.Uint("permissionID", permissionID),
			zap.Error(err))
		return fmt.Errorf("failed to remove permission %d from role %d: %w", permissionID, roleID, err)
	}

	logging.Info("Successfully removed permission from role",
		zap.Uint("permissionID", permissionID),
		zap.String("permissionName", permission.Name),
		zap.Uint("roleID", roleID),
		zap.String("roleName", role.Name))
	return nil
}

func (s *PermissionService) SetRolePermissions(roleID uint, permissionIDs []uint) error {
	logging.Debug("Setting permissions for role",
		zap.Uint("roleID", roleID),
		zap.Int("permissionCount", len(permissionIDs)))

	var role models.Role
	if err := models.DB.Preload("Permissions").First(&role, roleID).Error; err != nil {
		logging.Error("Role not found", zap.Uint("roleID", roleID), zap.Error(err))
		return fmt.Errorf("role not found with ID %d: %w", roleID, err)
	}

	var permissions []models.Permission
	var missingPermissions []uint

	for _, id := range permissionIDs {
		var perm models.Permission
		if err := models.DB.First(&perm, id).Error; err != nil {
			logging.Warn("Permission not found, skipping", zap.Uint("permissionID", id))
			missingPermissions = append(missingPermissions, id)
			continue
		}
		permissions = append(permissions, perm)
	}

	if len(missingPermissions) > 0 {
		logging.Warn("Some permission IDs were not found", zap.Int("missingCount", len(missingPermissions)))
	}

	if err := models.DB.Model(&role).Association("Permissions").Replace(permissions); err != nil {
		logging.Error("Failed to set permissions for role",
			zap.Uint("roleID", roleID),
			zap.Error(err))
		return fmt.Errorf("failed to set permissions for role %d: %w", roleID, err)
	}

	logging.Info("Successfully set permissions for role",
		zap.Uint("roleID", roleID),
		zap.String("roleName", role.Name),
		zap.Int("permissionCount", len(permissions)))
	return nil
}

func (s *PermissionService) InitDefaultPermissions() error {
	logging.Info("Initializing default permissions")

	defaultPermissions := []struct {
		Name        string
		Description string
		Resource    string
		Action      string
	}{
		{"user:read", "View users", models.ResourceUsers, models.ActionRead},
		{"user:create", "Create users", models.ResourceUsers, models.ActionCreate},
		{"user:update", "Update users", models.ResourceUsers, models.ActionUpdate},
		{"user:delete", "Delete users", models.ResourceUsers, models.ActionDelete},

		{"role:read", "View roles", models.ResourceRoles, models.ActionRead},
		{"role:create", "Create roles", models.ResourceRoles, models.ActionCreate},
		{"role:update", "Update roles", models.ResourceRoles, models.ActionUpdate},
		{"role:delete", "Delete roles", models.ResourceRoles, models.ActionDelete},

		{"permission:read", "View permissions", models.ResourcePermissions, models.ActionRead},

		{"api_key:read", "View API keys", models.ResourceAPIKeys, models.ActionRead},
		{"api_key:create", "Create API keys", models.ResourceAPIKeys, models.ActionCreate},
		{"api_key:update", "Update API keys", models.ResourceAPIKeys, models.ActionUpdate},
		{"api_key:delete", "Delete API keys", models.ResourceAPIKeys, models.ActionDelete},

		{"subnet:read", "View subnets", models.ResourceSubnets, models.ActionRead},
		{"subnet:create", "Create subnets", models.ResourceSubnets, models.ActionCreate},
		{"subnet:update", "Update subnets", models.ResourceSubnets, models.ActionUpdate},
		{"subnet:delete", "Delete subnets", models.ResourceSubnets, models.ActionDelete},

		{"ip:read", "View IPs", models.ResourceIPs, models.ActionRead},
		{"ip:lock", "Lock IPs", models.ResourceIPs, models.ActionLock},
		{"ip:unlock", "Unlock IPs", models.ResourceIPs, models.ActionUnlock},
		{"ip:scan", "Scan IPs", models.ResourceIPs, models.ActionScan},
		{"ip:reclaim", "Reclaim IPs", models.ResourceIPs, models.ActionReclaim},
		{"ip:allocate", "Allocate IPs", models.ResourceIPs, models.ActionAllocate},
		{"ip:update_status", "Update IP status", models.ResourceIPs, models.ActionUpdateStatus},

		{"request:read", "View requests", models.ResourceRequests, models.ActionRead},
		{"request:create", "Create requests", models.ResourceRequests, models.ActionCreate},
		{"request:approve", "Approve requests", models.ResourceRequests, models.ActionApprove},
		{"request:reject", "Reject requests", models.ResourceRequests, models.ActionReject},
		{"request:delete", "Delete requests", models.ResourceRequests, models.ActionDelete},

		{"audit:read", "View audit logs", models.ResourceAudit, models.ActionRead},
	}

	createdCount := 0
	skippedCount := 0

	for _, p := range defaultPermissions {
		var existing models.Permission
		result := models.DB.Where("name = ?", p.Name).First(&existing)
		if result.Error != nil {
			_, err := s.CreatePermission(p.Name, p.Description, p.Resource, p.Action)
			if err != nil {
				logging.Error("Failed to create permission", zap.String("name", p.Name), zap.Error(err))
				return err
			}
			createdCount++
		} else {
			logging.Debug("Permission already exists, skipping", zap.String("name", p.Name))
			skippedCount++
		}
	}

	logging.Info("Permission initialization complete",
		zap.Int("created", createdCount),
		zap.Int("skipped", skippedCount))
	return nil
}

func (s *PermissionService) InitRolePermissions() error {
	logging.Info("Initializing role-permission mappings")

	if err := s.InitDefaultPermissions(); err != nil {
		logging.Error("Failed to initialize default permissions", zap.Error(err))
		return err
	}

	rolePermissions := map[string][]string{
		string(models.RoleAdmin): {
			"user:read", "user:create", "user:update", "user:delete",
			"role:read", "role:create", "role:update", "role:delete",
			"permission:read",
			"api_key:read", "api_key:create", "api_key:update", "api_key:delete",
			"subnet:read", "subnet:create", "subnet:update", "subnet:delete",
			"ip:read", "ip:lock", "ip:unlock", "ip:scan", "ip:reclaim", "ip:allocate", "ip:update_status",
			"request:read", "request:create", "request:approve", "request:reject", "request:delete",
			"audit:read",
		},
		string(models.RoleManagement): {
			"permission:read",
			"subnet:read", "subnet:create", "subnet:update", "subnet:delete",
			"ip:read", "ip:lock", "ip:unlock", "ip:scan", "ip:reclaim", "ip:allocate",
			"request:read", "request:create", "request:approve", "request:reject", "request:delete",
			"audit:read",
		},
		string(models.RoleUser): {
			"subnet:read",
			"ip:read", "ip:scan",
			"request:read", "request:create", "request:delete",
			"audit:read",
		},
	}

	for roleName, permissionNames := range rolePermissions {
		var role models.Role
		if err := models.DB.Where("name = ?", roleName).Preload("Permissions").First(&role).Error; err != nil {
			logging.Warn("Role not found, skipping permission assignment", zap.String("roleName", roleName))
			continue
		}

		// Get current permissions for this role
		var currentPermNames []string
		for _, p := range role.Permissions {
			currentPermNames = append(currentPermNames, p.Name)
		}

		var permissionsToAdd []models.Permission
		var missingPerms []string

		for _, permName := range permissionNames {
			// Skip if permission already assigned
			if contains(currentPermNames, permName) {
				continue
			}

			var perm models.Permission
			if err := models.DB.Where("name = ?", permName).First(&perm).Error; err != nil {
				logging.Warn("Permission not found, skipping", zap.String("permissionName", permName))
				missingPerms = append(missingPerms, permName)
				continue
			}
			permissionsToAdd = append(permissionsToAdd, perm)
		}

		if len(missingPerms) > 0 {
			logging.Warn("Some permissions were not found for role",
				zap.String("roleName", roleName),
				zap.Int("missingCount", len(missingPerms)))
		}

		if len(permissionsToAdd) > 0 {
			if err := models.DB.Model(&role).Association("Permissions").Append(permissionsToAdd); err != nil {
				logging.Error("Failed to append permissions to role",
					zap.String("roleName", roleName),
					zap.Error(err))
				return err
			}
			logging.Info("Added permissions to role",
				zap.String("roleName", roleName),
				zap.Int("addedCount", len(permissionsToAdd)))
		} else {
			logging.Debug("No new permissions to add for role", zap.String("roleName", roleName))
		}
	}
	logging.Info("Role-permission mappings initialization complete")
	return nil
}
