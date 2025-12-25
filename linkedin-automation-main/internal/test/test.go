package test

import (
	"github.com/go-rod/rod"
	"gopkg.in/yaml.v3"
	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
)

// Test function to ensure dependencies are properly imported
func TestDependencies() {
	// This is just to ensure dependencies are recognized
	_ = rod.New()
	_ = &yaml.Decoder{}
	_ = env.Parse(&struct{}{})
	_ = validator.New()
}