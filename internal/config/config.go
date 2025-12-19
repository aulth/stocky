package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Database DBConfig
	Server   ServerConfig
	Stock    StockConfig
	Logging  LoggingConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type ServerConfig struct {
	Port string
	Env  string
}

type StockConfig struct {
	PriceUpdateIntervalMinutes int
	PriceAPITimeoutSeconds     int
}

type LoggingConfig struct {
	Level string
}

var globalConfig *Config

// LoadConfig loads configuration from .env file and environment variables
func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// Add default values
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "postgres")
	viper.SetDefault("DB_NAME", "assignment")
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("SERVER_ENV", "development")
	viper.SetDefault("STOCK_PRICE_UPDATE_INTERVAL_MINUTES", "60")
	viper.SetDefault("STOCK_PRICE_API_TIMEOUT_SECONDS", "10")
	viper.SetDefault("LOG_LEVEL", "info")

	// Read environment variables
	viper.AutomaticEnv()

	// Try to read from .env file, but don't fail if it doesn't exist
	_ = viper.ReadInConfig()

	cfg := &Config{
		Database: DBConfig{
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetString("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			Name:     viper.GetString("DB_NAME"),
		},
		Server: ServerConfig{
			Port: viper.GetString("SERVER_PORT"),
			Env:  viper.GetString("SERVER_ENV"),
		},
		Stock: StockConfig{
			PriceUpdateIntervalMinutes: viper.GetInt("STOCK_PRICE_UPDATE_INTERVAL_MINUTES"),
			PriceAPITimeoutSeconds:     viper.GetInt("STOCK_PRICE_API_TIMEOUT_SECONDS"),
		},
		Logging: LoggingConfig{
			Level: viper.GetString("LOG_LEVEL"),
		},
	}

	globalConfig = cfg
	return cfg, nil
}

// GetConfig returns the global config instance
func GetConfig() *Config {
	if globalConfig == nil {
		log.Fatal("Config not loaded. Call LoadConfig() first.")
	}
	return globalConfig
}
