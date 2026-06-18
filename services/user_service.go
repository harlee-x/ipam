package services

import (
	"fmt"
	"ipam/models"
	"ipam/pkg/logging"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(username, email, preferredName string, roleNames []string, password string) (*models.User, error) {
	logging.Info("Attempting to create new user",
		zap.String("username", username),
		zap.String("email", email),
		zap.String("preferred_name", preferredName),
		zap.Strings("roles", roleNames))

	// Validate required fields
	if username == "" {
		logging.Warn("User creation failed: username is empty")
		return nil, fmt.Errorf("用户名不能为空")
	}

	if len(roleNames) == 0 {
		logging.Warn("User creation failed: no roles specified", zap.String("username", username))
		return nil, fmt.Errorf("必须为用户分配至少一个角色")
	}

	if password == "" {
		logging.Warn("User creation failed: password is empty", zap.String("username", username))
		return nil, fmt.Errorf("密码不能为空")
	}

	// Check if user already exists
	var existingUser models.User
	result := models.DB.Where("username = ?", username).First(&existingUser)
	if result.Error == nil {
		logging.Warn("User creation failed: username already exists", zap.String("username", username))
		return nil, fmt.Errorf("用户名已存在")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		logging.Error("User creation failed: password hash error",
			zap.String("username", username),
			zap.Error(err))
		return nil, fmt.Errorf("密码加密失败: %v", err)
	}

	// Find roles by name
	var roles []models.Role
	for _, roleName := range roleNames {
		var role models.Role
		if err := models.DB.Where("name = ?", roleName).First(&role).Error; err != nil {
			logging.Warn("User creation failed: role not found",
				zap.String("role_name", roleName),
				zap.String("username", username))
			return nil, fmt.Errorf("角色 '%s' 不存在", roleName)
		}
		roles = append(roles, role)
	}

	if len(roles) == 0 {
		logging.Warn("User creation failed: no valid roles found",
			zap.String("username", username),
			zap.Strings("requested_roles", roleNames))
		return nil, fmt.Errorf("未找到有效的角色")
	}

	// Convert empty email to nil
	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}

	user := &models.User{
		Username:      username,
		Email:         emailPtr,
		PreferredName: preferredName,
		Roles:         roles,
		Password:      string(hashedPassword),
		IsActive:      true,
	}

	if err := models.DB.Create(user).Error; err != nil {
		logging.Error("User creation failed: database error",
			zap.String("username", username),
			zap.Error(err))
		return nil, fmt.Errorf("创建用户失败: %v", err)
	}

	logging.Info("User created successfully",
		zap.Uint("user_id", user.ID),
		zap.String("username", username))

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	if err := models.DB.Preload("Roles").Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := models.DB.Preload("Roles").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUsers retrieves all users
func (s *UserService) GetUsers() ([]models.User, error) {
	var users []models.User
	if err := models.DB.Preload("Roles").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// UpdateUserRoles updates user roles
func (s *UserService) UpdateUserRoles(userID uint, roleNames []string) error {
	var user models.User
	if err := models.DB.Preload("Roles").First(&user, userID).Error; err != nil {
		return err
	}

	var roles []models.Role
	for _, roleName := range roleNames {
		var role models.Role
		if err := models.DB.Where("name = ?", roleName).First(&role).Error; err != nil {
			return fmt.Errorf("role %s not found", roleName)
		}
		roles = append(roles, role)
	}

	if err := models.DB.Model(&user).Association("Roles").Replace(roles); err != nil {
		return err
	}

	return nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id uint) error {
	return models.DB.Delete(&models.User{}, id).Error
}

// VerifyPassword verifies if the provided password matches the stored hash
func (s *UserService) VerifyPassword(user *models.User, password string) bool {
	if user == nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil
}
