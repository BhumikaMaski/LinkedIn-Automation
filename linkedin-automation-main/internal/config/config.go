// Package config handles application configuration loading and validation
package config

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	LinkedIn LinkedInConfig `yaml:"linkedin" envPrefix:"LINKEDIN_" validate:"required"`
	Browser  BrowserConfig  `yaml:"browser" envPrefix:"BROWSER_" validate:"required"`
	Stealth  StealthConfig  `yaml:"stealth" envPrefix:"STEALTH_" validate:"required"`
	Logging  LogConfig      `yaml:"logging" envPrefix:"LOGGING_" validate:"required"`
}

// LinkedInConfig holds LinkedIn-specific configuration
type LinkedInConfig struct {
	Email               string `yaml:"email" env:"EMAIL" validate:"required,email"`
	Password            string `yaml:"password" env:"PASSWORD" validate:"required"`
	SessionFile         string `yaml:"session_file" env:"SESSION_FILE" validate:"required"`
	MaxConnectionsPerDay int    `yaml:"max_connections_per_day" env:"MAX_CONNECTIONS_PER_DAY" validate:"min=0,max=100"`
}

// BrowserConfig holds browser-specific configuration
type BrowserConfig struct {
	Headless       bool   `yaml:"headless" env:"HEADLESS"`
	UserAgent      string `yaml:"user_agent" env:"USER_AGENT"`
	ViewportWidth  int    `yaml:"viewport_width" env:"VIEWPORT_WIDTH" validate:"min=800,max=3840"`
	ViewportHeight int    `yaml:"viewport_height" env:"VIEWPORT_HEIGHT" validate:"min=600,max=2160"`
}

// StealthConfig holds stealth-specific configuration
type StealthConfig struct {
	EnableMouseSimulation  bool `yaml:"enable_mouse_simulation" env:"ENABLE_MOUSE_SIMULATION"`
	EnableTypingSimulation bool `yaml:"enable_typing_simulation" env:"ENABLE_TYPING_SIMULATION"`
	EnableRandomDelays     bool `yaml:"enable_random_delays" env:"ENABLE_RANDOM_DELAYS"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level string `yaml:"level" env:"LEVEL" validate:"oneof=debug info warn error"`
	File  string `yaml:"file" env:"FILE"`
}

// LoadConfig loads configuration from YAML file and environment variables
func LoadConfig(configPath string) (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Create default config
	cfg := &Config{
		LinkedIn: LinkedInConfig{
			SessionFile:         "./sessions/linkedin_session.json",
			MaxConnectionsPerDay: 50,
		},
		Browser: BrowserConfig{
			Headless:       false,
			UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
			ViewportWidth:  1920,
			ViewportHeight: 1080,
		},
		Stealth: StealthConfig{
			EnableMouseSimulation:  true,
			EnableTypingSimulation: true,
			EnableRandomDelays:     true,
		},
		Logging: LogConfig{
			Level: "info",
			File:  "./logs/linkedin_automation.log",
		},
	}

	// Load from YAML file if it exists
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config YAML: %w", err)
		}
	}

	// Override with environment variables
	if err := env.ParseWithOptions(cfg, env.Options{
		Prefix: "APP_",
	}); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	// Validate config
	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}