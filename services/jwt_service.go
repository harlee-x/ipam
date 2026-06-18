package services

import (
	"ipam/config"
	"ipam/models"
	"ipam/pkg/logging"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type Claims struct {
	UserID   uint     `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// GenerateJWTToken generates a JWT token for the user
func GenerateJWTToken(user *models.User) (string, error) {
	cfg := config.LoadConfig()

	logging.Debug("Generating JWT token for user",
		zap.String("username", user.Username),
		zap.Strings("roles", user.GetRoleNames()))
	// Convert roles to strings
	roleStrings := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roleStrings[i] = role.Name
	}

	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Roles:    roleStrings,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.Server.TokenExpire) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Use a secret key from config or a default one
	secretKey := []byte(cfg.Server.JWTSecret)
	if len(secretKey) == 0 {
		secretKey = []byte("your-secret-key-change-this-in-production")
	}

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateJWTToken validates a JWT token and returns the claims
func ValidateJWTToken(tokenString string) (*Claims, error) {
	cfg := config.LoadConfig()

	secretKey := []byte(cfg.Server.JWTSecret)
	if len(secretKey) == 0 {
		secretKey = []byte("your-secret-key-change-this-in-production")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}
