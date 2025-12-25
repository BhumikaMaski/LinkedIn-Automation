package test

import (
	"os"
	"testing"

	"linkedin-automation/internal/config"
)

func TestConfigLoading(t *testing.T) {
	// Set environment variables for testing
	os.Setenv("APP_LINKEDIN_EMAIL", "test@example.com")
	os.Setenv("APP_LINKEDIN_PASSWORD", "testpassword")

	// Test that config can be loaded
	cfg, err := config.LoadConfig("../config.yaml")
	if err != nil {
		t.Errorf("Failed to load config: %v", err)
	}

	// Test that config has expected values
	if cfg.LinkedIn.SessionFile == "" {
		t.Error("Session file path is empty")
	}

	if cfg.Browser.ViewportWidth <= 0 {
		t.Error("Viewport width is not set correctly")
	}

	if cfg.Browser.ViewportHeight <= 0 {
		t.Error("Viewport height is not set correctly")
	}

	// Clean up environment variables
	os.Unsetenv("APP_LINKEDIN_EMAIL")
	os.Unsetenv("APP_LINKEDIN_PASSWORD")
}