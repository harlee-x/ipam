package database

import (
	"fmt"
	"ipam/config"
	"ipam/models"
	"ipam/pkg/logging"
	"ipam/services"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) error {
	logging.Info("Initializing database connection...")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.GetDBHost(),
		cfg.GetDBPort(),
		cfg.GetDBUser(),
		cfg.GetDBPassword(),
		cfg.GetDBName(),
	)

	logging.Debug("Database DSN", zap.String("host", cfg.GetDBHost()), zap.String("port", cfg.GetDBPort()), zap.String("dbname", cfg.GetDBName()))

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logging.Error("Failed to connect to database", zap.Error(err))
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	logging.Info("Database connection established")

	// Auto migrate
	logging.Info("Starting database migration...")
	err = DB.AutoMigrate(
		&models.Subnet{},
		&models.IPAddress{},
		&models.IPRequest{},
		&models.User{},
		&models.Role{},
		&models.UserRoleAssociation{},
		&models.AuditLog{},
		&models.APIKey{},
		&models.Permission{},
	)
	if err != nil {
		logging.Error("Failed to migrate database", zap.Error(err))
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	logging.Info("Database migration completed successfully")

	// Drop legacy columns that are no longer in the model
	if err := dropLegacyColumns(DB); err != nil {
		logging.Warn("Failed to drop legacy columns", zap.Error(err))
	}

	// Initialize admin user if no users exist
	logging.Info("Checking if admin user initialization is needed...")
	if err := initializeAdminUser(); err != nil {
		logging.Warn("Failed to initialize admin user", zap.Error(err))
	}

	models.SetDatabase(DB)

	// Initialize default roles
	logging.Info("Initializing default roles...")
	if err := initializeDefaultRoles(); err != nil {
		logging.Warn("Failed to initialize default roles", zap.Error(err))
	}

	// Initialize permissions and role-permission mappings
	logging.Info("Initializing permissions...")
	if err := initializePermissions(); err != nil {
		logging.Warn("Failed to initialize permissions", zap.Error(err))
	}

	logging.Info("Database initialization completed successfully")
	return nil
}

func dropLegacyColumns(db *gorm.DB) error {
	// Drop columns from audit_logs that are no longer in the model
	legacyColumns := []struct {
		table  string
		column string
	}{
		{"audit_logs", "user_id"},
		{"audit_logs", "resource_id"},
	}

	for _, lc := range legacyColumns {
		// Check if column exists before dropping
		var exists bool
		err := db.Raw(`
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = ? AND column_name = ?
			)
		`, lc.table, lc.column).Scan(&exists).Error
		if err != nil {
			logging.Warn("Failed to check column existence", zap.String("table", lc.table), zap.String("column", lc.column), zap.Error(err))
			continue
		}
		if exists {
			sql := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", lc.table, lc.column)
			if err := db.Exec(sql).Error; err != nil {
				logging.Warn("Failed to drop legacy column", zap.String("table", lc.table), zap.String("column", lc.column), zap.Error(err))
			} else {
				logging.Info("Dropped legacy column", zap.String("table", lc.table), zap.String("column", lc.column))
			}
		}
	}
	return nil
}

func initializeAdminUser() error {
	var count int64
	if err := DB.Model(&models.User{}).Count(&count).Error; err != nil {
		logging.Error("Error counting users", zap.Error(err))
		return err
	}

	logging.Debug("Current user count", zap.Int64("count", count))

	// Check if admin user specifically exists
	var adminUser models.User
	result := DB.Where("username = ?", "admin").Preload("Roles").First(&adminUser)

	if result.Error == nil {
		// Check if admin user has roles, if not, update it
		if len(adminUser.Roles) == 0 {
			logging.Info("Admin user exists but has no roles, updating with role_admin")
			// Find the admin role
			var adminRole models.Role
			if err := DB.Where("name = ?", string(models.RoleAdmin)).First(&adminRole).Error; err != nil {
				logging.Error("Error finding admin role", zap.Error(err))
				return err
			}
			adminUser.Roles = []models.Role{adminRole}
			if err := DB.Save(&adminUser).Error; err != nil {
				logging.Error("Error updating admin user roles", zap.Error(err))
				return err
			}
			logging.Info("Admin user roles updated successfully")
		} else {
			logging.Info("Admin user already exists with roles, skipping initialization")
		}
		return nil
	}

	logging.Info("Admin user not found, creating default admin user...")

	// Create default admin user
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), 14)
	if err != nil {
		logging.Error("Error hashing password", zap.Error(err))
		return err
	}

	// Find or create the admin role
	var adminRole models.Role
	if err := DB.Where("name = ?", string(models.RoleAdmin)).First(&adminRole).Error; err != nil {
		// Create the role if it doesn't exist
		adminRole = models.Role{
			Name:        string(models.RoleAdmin),
			Description: "Administrator with full system access",
		}
		if err := DB.Create(&adminRole).Error; err != nil {
			logging.Error("Error creating admin role", zap.Error(err))
			return err
		}
		logging.Info("Admin role created successfully")
	}

	adminEmail := "admin@ipam.local"
	admin := &models.User{
		Username:      "admin",
		PreferredName: "System Administrator",
		Email:         &adminEmail,
		Roles:         []models.Role{adminRole},
		Password:      string(hashedPassword),
		IsActive:      true,
	}

	if err := DB.Create(admin).Error; err != nil {
		logging.Error("Error creating admin user", zap.Error(err))
		return err
	}

	logging.Info("Default admin user created successfully", zap.String("username", "admin"))
	return nil
}

func initializeDefaultRoles() error {
	roles := []models.Role{
		{
			Name:        string(models.RoleAdmin),
			Description: "拥有完全系统访问权限的管理员",
			Type:        "system",
		},
		{
			Name:        string(models.RoleManagement),
			Description: "具有子网和 IP 管理权限的管理用户",
			Type:        "system",
		},
		{
			Name:        string(models.RoleUser),
			Description: "具有只读和请求权限的常规用户",
			Type:        "system",
		},
	}

	for _, role := range roles {
		var existingRole models.Role
		result := DB.Where("name = ?", role.Name).First(&existingRole)
		if result.Error != nil {
			// Role doesn't exist, create it
			if err := DB.Create(&role).Error; err != nil {
				logging.Error("Error creating role", zap.String("role", role.Name), zap.Error(err))
				return err
			}
			logging.Info("Created role", zap.String("role", role.Name))
		}
	}

	logging.Info("Default roles initialized successfully")
	return nil
}

func initializePermissions() error {
	permService := services.NewPermissionService()
	if err := permService.InitRolePermissions(); err != nil {
		return err
	}
	logging.Info("Permissions and role-permission mappings initialized successfully")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}
