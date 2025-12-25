// Package auth handles LinkedIn authentication and session management
package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/storage"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Session represents a LinkedIn session with cookies
type Session struct {
	Cookies []*proto.NetworkCookie `json:"cookies"`
	Created time.Time     `json:"created"`
	Expires time.Time     `json:"expires"`
}

// AuthManager handles LinkedIn authentication
type AuthManager struct {
	config  *config.Config
	browser *browser.BrowserManager
	storage *storage.StorageManager
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(cfg *config.Config, browser *browser.BrowserManager, storage *storage.StorageManager) *AuthManager {
	return &AuthManager{
		config:  cfg,
		browser: browser,
		storage: storage,
	}
}

// Login attempts to log into LinkedIn
func (am *AuthManager) Login() error {
	fmt.Println("Starting login process...")
	
	// Try to load existing session first
	session, err := am.loadSession()
	if err == nil && !session.Expired() {
		fmt.Println("Found valid session, attempting to use it...")
		// Use existing session
		return am.useSession(session)
	}

	// No valid session, perform login
	fmt.Println("Creating new browser page for login...")
	page, err := am.browser.NewPage()
	if err != nil {
		return fmt.Errorf("failed to create new page: %w", err)
	}

	// Navigate to LinkedIn login page
	fmt.Println("Navigating to LinkedIn login page...")
	if err := am.browser.Navigate("https://www.linkedin.com/login"); err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	// Wait for email field
	fmt.Println("Waiting for login page to load...")
	if err := am.browser.WaitWithTimeout("#username", time.Second*10); err != nil {
		return fmt.Errorf("login page didn't load properly: %w", err)
	}

	fmt.Println("Login page loaded successfully")
	
	// Try to login with credentials
	fmt.Println("Attempting to login with credentials from .env...")
	if err := am.attemptLogin(page); err != nil {
		fmt.Printf("Login attempt failed: %v\n", err)
		// If login failed, check if it's due to incorrect credentials and retry
		if am.hasErrorMessage(page) {
			fmt.Println("Detected login error message on page. This could be due to:")
			fmt.Println("1. Incorrect credentials")
			fmt.Println("2. LinkedIn security measures detecting automation")
			fmt.Println("3. Network issues")
			
			// Try to get the actual error message
			if errorMsg := am.getErrorMessage(page); errorMsg != "" {
				fmt.Printf("Specific error message: %s\n", errorMsg)
				
				// If it's specifically about wrong email or password, suggest checking credentials
				if containsIgnoreCase(errorMsg, "wrong") || containsIgnoreCase(errorMsg, "incorrect") ||
				   containsIgnoreCase(errorMsg, "invalid") {
					fmt.Println("Please verify that the credentials in your .env file are correct.")
					fmt.Printf("Current email in config: %s\n", am.config.LinkedIn.Email)
					fmt.Println("Current password in config: ******** (masked for security)")
				}
			}
			
			return fmt.Errorf("login failed with error message: %w", err)
		}
		return err
	}

	fmt.Println("Login successful, saving session...")
	// Save session
	return am.saveSession()
}

// attemptLogin performs the actual login attempt
func (am *AuthManager) attemptLogin(page *rod.Page) error {
	fmt.Printf("Entering email: %s\n", am.config.LinkedIn.Email)
	
	// Clear the email field first to ensure it's empty
	emailElement, err := page.Element("#username")
	if err != nil {
		return fmt.Errorf("failed to find email field: %w", err)
	}
	emailElement.MustSelectAllText()
	emailElement.MustInput("")
	
	// Enter email with accurate typing (no human simulation for credentials)
	if err := am.enterTextAccurately("#username", am.config.LinkedIn.Email); err != nil {
		return fmt.Errorf("failed to enter email: %w", err)
	}

	fmt.Printf("Entering password: %s (masked)\n", maskPassword(am.config.LinkedIn.Password))
	
	// Clear the password field first to ensure it's empty
	passwordElement, err := page.Element("#password")
	if err != nil {
		return fmt.Errorf("failed to find password field: %w", err)
	}
	passwordElement.MustSelectAllText()
	passwordElement.MustInput("")
	
	// Enter password with accurate typing (no human simulation for credentials)
	if err := am.enterTextAccurately("#password", am.config.LinkedIn.Password); err != nil {
		return fmt.Errorf("failed to enter password: %w", err)
	}

	fmt.Println("Clicking login button...")
	
	// Click login button
	if err := am.browser.Click("button[type='submit']"); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	// Wait for navigation or CAPTCHA
	fmt.Println("Waiting for login response...")
	time.Sleep(time.Second * 5)

	// Check if we're on the feed page (successful login)
	currentURL, err := page.Info()
	if err != nil {
		return fmt.Errorf("failed to get page info: %w", err)
	}

	fmt.Printf("Current page URL after login attempt: %s\n", currentURL.URL)
	
	// Check for CAPTCHA or 2FA
	if am.isCaptchaPage(page) {
		return fmt.Errorf("captcha detected - manual intervention required")
	}

	if am.isTwoFactorPage(page) {
		return fmt.Errorf("two-factor authentication detected - manual intervention required")
	}

	// Check if login was successful
	// LinkedIn might redirect to different pages after login, not just the feed
	if currentURL.URL == "https://www.linkedin.com/login" {
		// Still on login page, check for error messages
		if am.hasErrorMessage(page) {
			return fmt.Errorf("login failed - incorrect credentials or security check")
		}
		// No error message but still on login page - might be security check
		return fmt.Errorf("login appears to have failed - still on login page")
	}
	
	// Check if we're on a checkpoint page (security verification)
	if strings.Contains(currentURL.URL, "checkpoint") {
		return fmt.Errorf("security checkpoint detected - manual intervention required")
	}
	
	// If we're not on the login page anymore, consider it a success
	// This could be the feed page or another LinkedIn page
	fmt.Println("Login appears successful - redirected from login page")
	return nil
}

// enterTextAccurately enters text accurately without human-like typing simulation
func (am *AuthManager) enterTextAccurately(selector, text string) error {
	// Temporarily disable typing simulation for credential entry
	originalSetting := am.config.Stealth.EnableTypingSimulation
	am.config.Stealth.EnableTypingSimulation = false
	
	// Enter text
	err := am.browser.Type(selector, text)
	
	// Restore original setting
	am.config.Stealth.EnableTypingSimulation = originalSetting
	
	return err
}

// maskPassword masks a password for logging
func maskPassword(password string) string {
	if len(password) <= 2 {
		return "**"
	}
	return password[:2] + strings.Repeat("*", len(password)-2)
}

// getErrorMessage retrieves the actual error message from the page
func (am *AuthManager) getErrorMessage(page *rod.Page) string {
	// Check for common error message indicators
	errorSelectors := []string{
		"#error-for-password",
		"#error-for-username",
		".alert-error",
		".error-message",
		"div[role='alert']",
	}
	
	for _, selector := range errorSelectors {
		if element, err := page.Element(selector); err == nil {
			// Check if element has text content
			if text, err := element.Text(); err == nil && text != "" {
				return text
			}
		}
	}
	
	return ""
}

// loadSession loads a saved session from file
func (am *AuthManager) loadSession() (*Session, error) {
	// Ensure sessions directory exists
	dir := filepath.Dir(am.config.LinkedIn.SessionFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(am.config.LinkedIn.SessionFile)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// saveSession saves the current browser session to file
func (am *AuthManager) saveSession() error {
	page := am.browser.GetCurrentPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	// Get all cookies
	cookies, err := page.Cookies([]string{})
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	// Create session
	session := &Session{
		Cookies: cookies,
		Created: time.Now(),
		Expires: time.Now().Add(time.Hour * 24 * 7), // Expire in 7 days
	}

	// Marshal to JSON
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	// Ensure sessions directory exists
	dir := filepath.Dir(am.config.LinkedIn.SessionFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(am.config.LinkedIn.SessionFile, data, 0644)
}

// useSession applies a saved session to the browser
func (am *AuthManager) useSession(session *Session) error {
	page, err := am.browser.NewPage()
	if err != nil {
		return fmt.Errorf("failed to create new page: %w", err)
	}

	// Set cookies
	for _, cookie := range session.Cookies {
		// Create cookie param with direct values
		name := cookie.Name
		value := cookie.Value
		domain := cookie.Domain
		path := cookie.Path
		httpOnly := cookie.HTTPOnly
		secure := cookie.Secure
		
		cookieParams := []*proto.NetworkCookieParam{
			{
				Name:     name,
				Value:    value,
				Domain:   domain,
				Path:     path,
				Expires:  cookie.Expires,
				HTTPOnly: httpOnly,
				Secure:   secure,
			},
		}
		if err := page.SetCookies(cookieParams); err != nil {
			return fmt.Errorf("failed to set cookie: %w", err)
		}
	}

	// Navigate to LinkedIn home to verify session
	if err := am.browser.Navigate("https://www.linkedin.com/feed/"); err != nil {
		return fmt.Errorf("failed to navigate to feed: %w", err)
	}

	// Check if we're still logged in
	currentURL, err := page.Info()
	if err != nil {
		return fmt.Errorf("failed to get page info: %w", err)
	}

	if currentURL.URL != "https://www.linkedin.com/feed/" {
		return fmt.Errorf("session invalid - redirected to: %s", currentURL.URL)
	}

	return nil
}

// isCaptchaPage checks if the current page is a CAPTCHA challenge
func (am *AuthManager) isCaptchaPage(page *rod.Page) bool {
	// Check for common CAPTCHA indicators
	selectors := []string{
		"div#captcha-challenge",
		"iframe[src*='captcha']",
		"input#captcha",
		"div.g-recaptcha",
	}
	
	for _, selector := range selectors {
		if _, err := page.Element(selector); err == nil {
			return true
		}
	}
	
	return false
}

// isTwoFactorPage checks if the current page is a two-factor authentication page
func (am *AuthManager) isTwoFactorPage(page *rod.Page) bool {
	// Check for common 2FA indicators
	selectors := []string{
		"input#pin",
		"input#code",
		"div#two-factor-auth",
		"form#two-factor-form",
	}
	
	for _, selector := range selectors {
		if _, err := page.Element(selector); err == nil {
			return true
		}
	}
	
	return false
}

// hasErrorMessage checks if the login page shows an error message
func (am *AuthManager) hasErrorMessage(page *rod.Page) bool {
	// Check for common error message indicators
	errorSelectors := []string{
		"#error-for-password",
		"#error-for-username",
		".alert-error",
		".error-message",
		"div[role='alert']",
	}
	
	for _, selector := range errorSelectors {
		if element, err := page.Element(selector); err == nil {
			// Check if element has text content
			if text, err := element.Text(); err == nil && text != "" {
				// Check if it contains "wrong" or "incorrect"
				if containsIgnoreCase(text, "wrong") || containsIgnoreCase(text, "incorrect") || 
				   containsIgnoreCase(text, "invalid") || containsIgnoreCase(text, "error") {
					return true
				}
			}
		}
	}
	
	return false
}

// containsIgnoreCase checks if a string contains a substring (case insensitive)
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && 
		strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// Expired checks if the session has expired
func (s *Session) Expired() bool {
	return time.Now().After(s.Expires)
}