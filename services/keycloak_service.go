package services

import (
	"encoding/json"
	"fmt"
	"ipam/config"
	"ipam/models"
	"net/http"
	"net/url"
	"strings"
)

// stringPtr converts a string to *string, returning nil for empty strings
func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type KeycloakService struct {
	cfg *config.Config
}

func NewKeycloakService(cfg *config.Config) *KeycloakService {
	return &KeycloakService{cfg: cfg}
}

// GetAuthURL returns the Keycloak authorization URL
func (s *KeycloakService) GetAuthURL() string {
	if !s.cfg.Keycloak.Enabled {
		return ""
	}

	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", s.cfg.Keycloak.ClientID)
	params.Set("redirect_uri", s.cfg.Keycloak.RedirectURI)
	params.Set("scope", "openid profile email")
	params.Set("state", generateState())

	return fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth?%s",
		s.cfg.Keycloak.BaseURL,
		s.cfg.Keycloak.Realm,
		params.Encode())
}

// ExchangeCodeForToken exchanges authorization code for access token
func (s *KeycloakService) ExchangeCodeForToken(code string) (map[string]interface{}, error) {
	if !s.cfg.Keycloak.Enabled {
		return nil, fmt.Errorf("Keycloak is not enabled")
	}

	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", s.cfg.Keycloak.ClientID)
	data.Set("client_secret", s.cfg.Keycloak.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", s.cfg.Keycloak.RedirectURI)

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token",
		s.cfg.Keycloak.BaseURL,
		s.cfg.Keycloak.Realm), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to exchange token: %s", resp.Status)
	}

	var tokenResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return nil, err
	}

	return tokenResponse, nil
}

// GetUserInfo retrieves user info from Keycloak using access token
func (s *KeycloakService) GetUserInfo(accessToken string) (map[string]interface{}, error) {
	if !s.cfg.Keycloak.Enabled {
		return nil, fmt.Errorf("Keycloak is not enabled")
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/realms/%s/protocol/openid-connect/userinfo",
		s.cfg.Keycloak.BaseURL,
		s.cfg.Keycloak.Realm), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %s", resp.Status)
	}

	var userInfo map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return userInfo, nil
}

// GetRolesFromKeycloak extracts roles from Keycloak user info
func (s *KeycloakService) GetRolesFromKeycloak(userInfo map[string]interface{}) []models.Role {
	var roleNames []string

	// Check for roles in the user info
	if roleList, ok := userInfo["roles"].([]interface{}); ok {
		for _, role := range roleList {
			if roleStr, ok := role.(string); ok {
				// Try to use the Keycloak role name directly
				roleNames = append(roleNames, roleStr)
			}
		}
	}

	// Find roles by name in the system
	var roles []models.Role
	var hasValidRole bool
	for _, roleName := range roleNames {
		var role models.Role
		if err := models.DB.Where("name = ?", roleName).First(&role).Error; err == nil {
			roles = append(roles, role)
			hasValidRole = true
		}
	}

	// If no valid roles found, use default role_user
	if !hasValidRole {
		var defaultRole models.Role
		if err := models.DB.Where("name = ?", string(models.RoleUser)).First(&defaultRole).Error; err == nil {
			roles = append(roles, defaultRole)
		}
	}

	return roles
}

// CreateOrUpdateUserFromKeycloak creates or updates a user from Keycloak user info
func (s *KeycloakService) CreateOrUpdateUserFromKeycloak(userInfo map[string]interface{}) (*models.User, error) {
	username := getStringFromMap(userInfo, "preferred_username")
	email := getStringFromMap(userInfo, "email")
	preferredName := getStringFromMap(userInfo, "preferred_username")
	keycloakID := getStringFromMap(userInfo, "sub")

	if username == "" {
		return nil, fmt.Errorf("username is required")
	}

	// Check if user exists by Keycloak ID
	var existingUser models.User
	result := models.DB.Where("keycloak_id = ?", keycloakID).First(&existingUser)

	roles := s.GetRolesFromKeycloak(userInfo)

	if result.Error == nil {
		// Update existing user
		existingUser.Username = username
		existingUser.Email = stringPtr(email)
		existingUser.PreferredName = preferredName
		if err := models.DB.Model(&existingUser).Association("Roles").Replace(roles); err != nil {
			return nil, err
		}
		if err := models.DB.Save(&existingUser).Error; err != nil {
			return nil, err
		}
		return &existingUser, nil
	}

	// Check if user exists by username
	result = models.DB.Where("username = ?", username).First(&existingUser)
	if result.Error == nil {
		// Update existing user with Keycloak ID
		existingUser.KeycloakID = keycloakID
		existingUser.Email = stringPtr(email)
		existingUser.PreferredName = preferredName
		if err := models.DB.Model(&existingUser).Association("Roles").Replace(roles); err != nil {
			return nil, err
		}
		if err := models.DB.Save(&existingUser).Error; err != nil {
			return nil, err
		}
		return &existingUser, nil
	}

	// Create new user
	user := &models.User{
		Username:      username,
		Email:         stringPtr(email),
		PreferredName: preferredName,
		Roles:         roles,
		//RoleNames:     roleNames,
		KeycloakID: keycloakID,
		IsActive:   true,
	}

	if err := models.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func getStringFromMap(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func generateState() string {
	// Generate a random state for CSRF protection
	// For simplicity, using a fixed string - in production use crypto/rand
	return "random_state_string"
}
