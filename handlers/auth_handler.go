package handlers

import (
	"fmt"
	"ipam/config"
	"ipam/middleware"
	"ipam/models"
	"ipam/pkg/logging"
	"ipam/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	userService     *services.UserService
	keycloakService *services.KeycloakService
	cfg             *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		userService:     services.NewUserService(),
		keycloakService: services.NewKeycloakService(cfg),
		cfg:             cfg,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// Login handles local user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user by username
	user, err := h.userService.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	logging.Debug("Login attempt - user roles", zap.Any("roles", user.Roles))

	// Verify password
	if !h.userService.VerifyPassword(user, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate JWT token
	token, err := services.GenerateJWTToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Add audit log for login
	auditService := services.NewAuditService()
	if err := auditService.AddAuditLog("local login", fmt.Sprintf("User %s logged in", user.Username), "user", user.Username, user.Username, c.ClientIP(), c.Request.UserAgent()); err != nil {
		logging.Warn("Failed to create audit log for login", zap.Error(err))
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  *user,
	})
}

// KeycloakLogin returns the Keycloak authorization URL
func (h *AuthHandler) KeycloakLogin(c *gin.Context) {
	if !h.cfg.IsKeycloakEnabled() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keycloak is not enabled"})
		return
	}

	authURL := h.keycloakService.GetAuthURL()
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// KeycloakCallback handles the Keycloak OAuth callback
func (h *AuthHandler) KeycloakCallback(c *gin.Context) {
	if !h.cfg.IsKeycloakEnabled() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keycloak is not enabled"})
		return
	}

	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code is required"})
		return
	}

	// Exchange code for token
	tokenResponse, err := h.keycloakService.ExchangeCodeForToken(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	// Get user info from Keycloak
	accessToken, _ := tokenResponse["access_token"].(string)
	userInfo, err := h.keycloakService.GetUserInfo(accessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
		return
	}

	// Create or update user from Keycloak
	user, err := h.keycloakService.CreateOrUpdateUserFromKeycloak(userInfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create/update user"})
		return
	}

	// Generate JWT token
	token, err := services.GenerateJWTToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Add audit log for Keycloak login
	auditService := services.NewAuditService()
	if err := auditService.AddAuditLog("openId login", fmt.Sprintf("User %s logged in via Keycloak", user.Username), "user", user.Username, user.Username, c.ClientIP(), c.Request.UserAgent()); err != nil {
		logging.Warn("Failed to create audit log for Keycloak login", zap.Error(err))
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  *user,
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	logging.Debug("Logout attempt", zap.Any("user", user), zap.Bool("exists", exists))

	// Audit log is recorded by AuditMiddleware automatically
	// Set resource name for audit logging
	if exists {
		c.Set("audit_action", "logout")
		c.Set("resource_name", user.Username)
		c.Set("audit_details", fmt.Sprintf("User %s logged out", user.Username))
	}

	// TODO: Implement token invalidation
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// GetCurrentUser returns the current authenticated user
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	// Populate RoleNames for frontend permission checks
	if len(user.RoleNames) == 0 && len(user.Roles) > 0 {
		user.RoleNames = make([]string, len(user.Roles))
		for i, role := range user.Roles {
			user.RoleNames[i] = role.Name
		}
	}

	c.JSON(http.StatusOK, user)
}
