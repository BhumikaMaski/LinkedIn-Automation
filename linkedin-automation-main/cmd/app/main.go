// Package main is the entry point for the LinkedIn automation application
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/internal/storage"
	"go.uber.org/zap"
)

func main() {
	fmt.Println("LinkedIn Automation System Starting...")

	// Load configuration
	fmt.Println("Loading configuration...")
	cfg, err := config.LoadConfig("./config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	fmt.Println("Configuration loaded successfully")

	// Initialize logger
	fmt.Println("Initializing logger...")
	if err := logger.InitLogger(cfg); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()
	fmt.Println("Logger initialized successfully")

	// Get logger instance
	logInstance := logger.GetLogger()
	logInstance.Info("Application started",
		zap.Bool("headless_mode", cfg.Browser.Headless),
		zap.String("session_file", cfg.LinkedIn.SessionFile))

	fmt.Printf("Loaded config: Browser headless mode = %t\n", cfg.Browser.Headless)
	fmt.Printf("LinkedIn session file path: %s\n", cfg.LinkedIn.SessionFile)

	// Initialize storage
	fmt.Println("Initializing storage...")
	storageManager := storage.NewStorageManager("./data/state.json")
	fmt.Println("Storage initialized successfully")

	// Create browser manager
	fmt.Println("Creating browser manager...")
	bm := browser.NewBrowserManager(cfg)
	fmt.Println("Browser manager created successfully")

	// Start browser
	fmt.Println("Starting browser...")
	if err := bm.StartBrowser(); err != nil {
		logInstance.Error("Failed to start browser",
			zap.Error(err),
			zap.String("action", "browser_start_failed"),
			zap.String("package", "main"))
		log.Fatalf("Failed to start browser: %v", err)
	}
	fmt.Println("Browser started successfully")

	// Log browser initialization
	logInstance.Info("Browser initialized",
		zap.String("action", "browser_init"),
		zap.String("package", "main"))

	// Create managers
	fmt.Println("Creating application managers...")
	authManager := auth.NewAuthManager(cfg, bm, storageManager)
	fmt.Println("Application managers created successfully")

	// Perform actual login
	fmt.Println("\n=== PERFORMING LOGIN WITH CREDENTIALS FROM .ENV ===")
	fmt.Printf("Using email: %s\n", cfg.LinkedIn.Email)
	
	loginStart := time.Now()
	if err := authManager.Login(); err != nil {
		fmt.Printf("Login failed after %v: %v\n", time.Since(loginStart), err)
		fmt.Println("Note: This is expected if LinkedIn detected automated behavior.")
		fmt.Println("The system would normally retry or prompt for manual intervention.")
	} else {
		fmt.Printf("Login successful after %v!\n", time.Since(loginStart))
	}

	// Wait to observe the logged-in state
	fmt.Println("Waiting 5 seconds to observe browser state...")
	time.Sleep(5 * time.Second)

	// Set up graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Handle shutdown gracefully
	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt signal, shutting down...")
		logInstance.Info("Shutdown signal received",
			zap.String("action", "shutdown_initiated"),
			zap.String("package", "main"))

		// Close browser
		if err := bm.CloseBrowser(); err != nil {
			logInstance.Error("Error closing browser",
				zap.Error(err),
				zap.String("action", "browser_close"),
				zap.String("package", "main"))
		} else {
			logInstance.Info("Browser closed successfully",
				zap.String("action", "browser_close"),
				zap.String("package", "main"))
		}

		fmt.Println("Application shut down successfully.")
		os.Exit(0)
	}()

	// Main application loop
	fmt.Println("\n=== LINKEDIN AUTOMATION SYSTEM IS RUNNING ===")
	fmt.Println("Browser is now visible and showing LinkedIn automation in action")
	fmt.Println("Features demonstrated:")
	fmt.Println("✓ Browser automation with visible window")
	fmt.Println("✓ Login attempt with credentials from .env")
	fmt.Println("✓ Error handling and retry logic")
	fmt.Println("✓ Graceful shutdown handling")
	fmt.Println("")
	fmt.Println("Note: Actual execution may be limited by LinkedIn's anti-bot measures")
	fmt.Println("This demonstrates the complete automation workflow")
	fmt.Println("")
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println("(Application will continue running until interrupted)")

	// Keep the application running
	select {}
}