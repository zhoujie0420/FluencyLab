package config

import (
	"os"
	"strconv"
)

// Config holds all configuration for the application.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Azure    AzureConfig
	OpenAI   OpenAIConfig
	WeChat   WeChatConfig
}

// ServerConfig holds server-related configuration.
type ServerConfig struct {
	Port string
	Mode string // "debug", "release", "test"
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// JWTConfig holds JWT authentication configuration.
type JWTConfig struct {
	Secret           string
	AccessExpiryMin  int
	RefreshExpiryDay int
}

// AzureConfig holds Azure Speech Service configuration.
type AzureConfig struct {
	SpeechKey    string
	SpeechRegion string
}

// OpenAIConfig holds OpenAI API configuration.
type OpenAIConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

// WeChatConfig holds WeChat OAuth configuration.
type WeChatConfig struct {
	AppID     string
	AppSecret string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "language_learning"),
		},
		JWT: JWTConfig{
			Secret:           getEnv("JWT_SECRET", "default-secret-change-me"),
			AccessExpiryMin:  getEnvInt("JWT_ACCESS_EXPIRY_MIN", 30),
			RefreshExpiryDay: getEnvInt("JWT_REFRESH_EXPIRY_DAY", 7),
		},
		Azure: AzureConfig{
			SpeechKey:    getEnv("AZURE_SPEECH_KEY", ""),
			SpeechRegion: getEnv("AZURE_SPEECH_REGION", "eastus"),
		},
		OpenAI: OpenAIConfig{
			APIKey:  getEnv("OPENAI_API_KEY", ""),
			Model:   getEnv("OPENAI_MODEL", "gpt-4o"),
			BaseURL: getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		},
		WeChat: WeChatConfig{
			AppID:     getEnv("WECHAT_APP_ID", ""),
			AppSecret: getEnv("WECHAT_APP_SECRET", ""),
		},
	}
}

// DSN returns the MySQL data source name for GORM connection.
func (c *DatabaseConfig) DSN() string {
	return c.User + ":" + c.Password + "@tcp(" + c.Host + ":" + c.Port + ")/" + c.Name + "?charset=utf8mb4&parseTime=True&loc=Local"
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
