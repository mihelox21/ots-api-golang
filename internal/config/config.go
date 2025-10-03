package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	CORS     CORSConfig
	Server   GameServerConfig
}

type AppConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

type CORSConfig struct {
	AllowedOrigins []string
}

type GameServerConfig struct {
	IP      string
	Port    int
	Timeout int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dbPort, err := strconv.Atoi(getEnv("DB_PORT", "3306"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	gameServerPort, err := strconv.Atoi(getEnv("GAME_SERVER_PORT", "7171"))
	if err != nil {
		return nil, fmt.Errorf("invalid GAME_SERVER_PORT: %w", err)
	}

	gameServerTimeout, err := strconv.Atoi(getEnv("GAME_SERVER_TIMEOUT", "5000"))
	if err != nil {
		return nil, fmt.Errorf("invalid GAME_SERVER_TIMEOUT: %w", err)
	}

	allowedOrigins := []string{
		"http://localhost:5000",
		"http://localhost:5173",
		"http://localhost:3001",
	}
	
	if frontendURL := getEnv("FRONTEND_URL", ""); frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	cfg := &Config{
		App: AppConfig{
			Port: getEnv("APP_PORT", "3000"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "otserver"),
		},
		CORS: CORSConfig{
			AllowedOrigins: allowedOrigins,
		},
		Server: GameServerConfig{
			IP:      getEnv("GAME_SERVER_IP", "127.0.0.1"),
			Port:    gameServerPort,
			Timeout: gameServerTimeout,
		},
	}

	if cfg.Database.User == "" {
		return nil, fmt.Errorf("DB_USER is required")
	}
	if cfg.Database.Name == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetDSN returns the MySQL Data Source Name
func (c *DatabaseConfig) GetDSN() string {
	// Format: username:password@tcp(host:port)/dbname?parseTime=true
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
	)
}


