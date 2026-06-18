package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type DatabaseConfig struct {
	Host     string `yaml:"host" env:"IPAM_DB_HOST"`
	Port     string `yaml:"port" env:"IPAM_DB_PORT"`
	User     string `yaml:"user" env:"IPAM_DB_USER"`
	Password string `yaml:"password" env:"IPAM_DB_PASSWORD"`
	Name     string `yaml:"name" env:"IPAM_DB_NAME"`
}

type ServerConfig struct {
	Port        string `yaml:"port" env:"IPAM_SERVER_PORT"`
	Debug       bool   `yaml:"debug" env:"IPAM_SERVER_DEBUG"`
	Concurrency int    `yaml:"concurrency" env:"IPAM_SERVER_CONCURRENCY"`
	JWTSecret   string `yaml:"jwt_secret" env:"IPAM_JWT_SECRET"`
	TokenExpire int    `yaml:"token_expire" env:"IPAM_JWT_EXPIRE"`
}

type KeycloakConfig struct {
	Enabled      bool   `yaml:"enabled" env:"IPAM_KEYCLOAK_ENABLED"`
	BaseURL      string `yaml:"base_url" env:"IPAM_KEYCLOAK_BASE_URL"`
	Realm        string `yaml:"realm" env:"IPAM_KEYCLOAK_REALM"`
	ClientID     string `yaml:"client_id" env:"IPAM_KEYCLOAK_CLIENT_ID"`
	ClientSecret string `yaml:"client_secret" env:"IPAM_KEYCLOAK_CLIENT_SECRET"`
	RedirectURI  string `yaml:"redirect_uri" env:"IPAM_KEYCLOAK_REDIRECT_URI"`
}

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Server   ServerConfig   `yaml:"server"`
	Keycloak KeycloakConfig `yaml:"keycloak"`
}

// defaultConfigContent 默认配置文件内容
const defaultConfigContent = `# IPAM 配置文件
# 所有配置项都可以通过环境变量覆盖，环境变量优先级更高

# 数据库配置
database:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  name: ipam

# 服务器配置
server:
  port: 8089
  debug: true
  concurrency: 20  # IP扫描并发数
  jwt_secret: "your-secret-key-change-this-in-production"
  token_expire: 1 # Token 过期时间, 单位分钟

# Keycloak 认证配置（可选）
keycloak:
  enabled: false
  base_url: https://sso.example.com/
  realm: your-realm
  client_id: your-client-id
  client_secret: your-client-secret
  redirect_uri: http://localhost:8089/callback
`

func LoadConfig() *Config {
	config := &Config{
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "",
			Name:     "ipam",
		},
		Server: ServerConfig{
			Port:        "8080",
			Debug:       false,
			Concurrency: 20,
			TokenExpire: 1440,
		},
	}

	// 1. 获取配置文件路径
	configPath := getConfigPath()

	// 2. 如果配置文件不存在，生成默认配置文件
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := generateDefaultConfig(configPath); err == nil {
			// 配置文件生成成功，继续加载
		}
	}

	// 3. 加载配置文件
	if data, err := os.ReadFile(configPath); err == nil {
		_ = yaml.Unmarshal(data, config)
	}

	// 4. 环境变量覆盖（优先级最高）- 使用反射自动映射
	loadEnvFromTags(config)

	return config
}

// generateDefaultConfig 生成默认配置文件
func generateDefaultConfig(configPath string) error {
	// 确保目录存在
	dir := filepath.Dir(configPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// 写入默认配置文件
	return os.WriteFile(configPath, []byte(defaultConfigContent), 0644)
}

// loadEnvFromTags 使用反射自动从结构体标签读取环境变量
func loadEnvFromTags(cfg interface{}) {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// 处理嵌套结构体
		if field.Kind() == reflect.Struct {
			loadEnvFromTags(field.Addr().Interface())
			continue
		}

		// 读取 env 标签
		envKey := fieldType.Tag.Get("env")
		if envKey == "" {
			continue
		}

		envValue := os.Getenv(envKey)
		if envValue == "" {
			continue
		}

		// 根据字段类型设置值
		switch field.Kind() {
		case reflect.String:
			field.SetString(envValue)
		case reflect.Bool:
			field.SetBool(parseBool(envValue))
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(envValue, 10, 64); err == nil {
				field.SetInt(n)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if n, err := strconv.ParseUint(envValue, 10, 64); err == nil {
				field.SetUint(n)
			}
		case reflect.Float32, reflect.Float64:
			if f, err := strconv.ParseFloat(envValue, 64); err == nil {
				field.SetFloat(f)
			}
		}
	}
}

// parseBool 解析布尔值，支持多种格式
func parseBool(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes" || s == "on" || s == "enable"
}

func getConfigPath() string {
	if _, err := os.Stat("config.yaml"); err == nil {
		return "config.yaml"
	}

	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		configPath := filepath.Join(exeDir, "config.yaml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}
	}

	return "config.yaml"
}

func (c *Config) GetDBHost() string         { return c.Database.Host }
func (c *Config) GetDBPort() string         { return c.Database.Port }
func (c *Config) GetDBUser() string         { return c.Database.User }
func (c *Config) GetDBPassword() string     { return c.Database.Password }
func (c *Config) GetDBName() string         { return c.Database.Name }
func (c *Config) GetServerPort() string     { return c.Server.Port }
func (c *Config) GetServerTokenExpire() int { return c.Server.TokenExpire }
func (c *Config) IsKeycloakEnabled() bool   { return c.Keycloak.Enabled }
func (c *Config) IsDebugMode() bool         { return c.Server.Debug }
func (c *Config) GetScanConcurrency() int   { return c.Server.Concurrency }
