package util

import (
	"log"

	"github.com/spf13/viper"
)

// Config stores application configuration
type Config struct {
	Database DatabaseConfig
	JWT      JWTConfig
	Server   ServerConfig
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	URL string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret   string
	Issuer   string
	Audience string
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
}

// LoadConfig loads configuration using Viper
func LoadConfig() (*Config, error) {
	// Set config file name and paths
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/huduma/")

	// Set default values
	viper.SetDefault("database.url", "postgres://postgres:postgres@localhost:5432/huduma?sslmode=disable")
	viper.SetDefault("jwt.secret", "your-secret-key-change-in-production")
	viper.SetDefault("jwt.issuer", "huduma-auth-service")
	viper.SetDefault("jwt.audience", "huduma-api")
	viper.SetDefault("server.port", "8080")

	// Enable environment variable override
	viper.AutomaticEnv()
	viper.SetEnvPrefix("HUDUMA")

	// Read config file (if exists)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("No config file found, using defaults and environment variables")
		} else {
			log.Printf("Error reading config file: %v", err)
		}
	} else {
		log.Printf("Using config file: %s", viper.ConfigFileUsed())
	}

	config := &Config{
		Database: DatabaseConfig{
			URL: viper.GetString("database.url"),
		},
		JWT: JWTConfig{
			Secret:   viper.GetString("jwt.secret"),
			Issuer:   viper.GetString("jwt.issuer"),
			Audience: viper.GetString("jwt.audience"),
		},
		Server: ServerConfig{
			Port: viper.GetString("server.port"),
		},
	}

	// Validate required configuration
	if config.JWT.Secret == "your-secret-key-change-in-production" {
		log.Println("WARNING: Using default JWT secret. Please set jwt.secret in config or HUDUMA_JWT_SECRET environment variable in production!")
	}

	return config, nil
}
