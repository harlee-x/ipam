package models

// UserRoleAssociation is the junction table for many-to-many relationship between users and roles
type UserRoleAssociation struct {
	UserID uint `gorm:"primaryKey" json:"user_id"`
	RoleID uint `gorm:"primaryKey" json:"role_id"`
	User   User `gorm:"foreignKey:UserID" json:"-"`
	Role   Role `gorm:"foreignKey:RoleID" json:"-"`
}

func (UserRoleAssociation) TableName() string {
	return "user_roles"
}
