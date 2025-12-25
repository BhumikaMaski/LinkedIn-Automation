// Package connect handles sending connection requests on LinkedIn
package connect

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/storage"
	"linkedin-automation/internal/stealth"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// ConnectManager handles sending connection requests
type ConnectManager struct {
	config  *config.Config
	browser *browser.BrowserManager
	storage *storage.StorageManager
}

// NewConnectManager creates a new connection manager
func NewConnectManager(cfg *config.Config, browser *browser.BrowserManager, storage *storage.StorageManager) *ConnectManager {
	return &ConnectManager{
		config:  cfg,
		browser: browser,
		storage: storage,
	}
}

// SendConnectionRequest sends a connection request to a profile
func (cm *ConnectManager) SendConnectionRequest(profileURL, note string) error {
	// Check if we've already sent a request to this profile
	if cm.storage.IsProfileConnected(profileURL) {
		return fmt.Errorf("connection request already sent to this profile")
	}

	// Check daily limit
	sentToday := cm.storage.GetSentConnectionRequestsCount()
	if sentToday >= cm.config.LinkedIn.MaxConnectionsPerDay {
		return fmt.Errorf("daily connection limit reached (%d)", cm.config.LinkedIn.MaxConnectionsPerDay)
	}

	// Navigate to profile page
	page, err := cm.browser.NewPage()
	if err != nil {
		return fmt.Errorf("failed to create new page: %w", err)
	}

	if err := cm.browser.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	// Wait for page to load
	time.Sleep(time.Second * 3)

	// Check if already connected
	if cm.isConnected(page) {
		return fmt.Errorf("already connected to this profile")
	}

	// Check if already sent request
	if cm.hasPendingRequest(page) {
		return fmt.Errorf("connection request already pending")
	}

	// Find and click the "Connect" button
	connectButton, err := page.Element("button.pvs-profile-actions__action[aria-label*='Connect']")
	if err != nil {
		// Try alternative selectors
		connectButton, err = page.Element("button[aria-label*='Invite'][aria-label*='to connect']")
		if err != nil {
			// Try another alternative
			connectButton, err = page.Element("button.artdeco-button[aria-label*='Connect']")
			if err != nil {
				return fmt.Errorf("connect button not found on profile page")
			}
		}
	}

	// Apply human-like mouse movement if enabled
	if cm.config.Stealth.EnableMouseSimulation {
		stealth.MoveMouseToElement(page, connectButton)
	}

	// Click the connect button
	if err := connectButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click connect button: %w", err)
	}

	// Wait for modal to appear
	time.Sleep(time.Second * 2)

	// Check if we need to add a note
	if note != "" {
		// Find and click "Add a note" button
		addNoteButton, err := page.Element("button[aria-label='Add a note']")
		if err == nil {
			// Apply human-like mouse movement if enabled
			if cm.config.Stealth.EnableMouseSimulation {
				stealth.MoveMouseToElement(page, addNoteButton)
			}

			// Click add note button
			if err := addNoteButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
				return fmt.Errorf("failed to click add note button: %w", err)
			}

			// Wait for text area
			time.Sleep(time.Second * 1)

			// Find text area and enter note
			textArea, err := page.Element("textarea#custom-message")
			if err != nil {
				return fmt.Errorf("note text area not found: %w", err)
			}

			// Apply human-like typing if enabled
			if cm.config.Stealth.EnableTypingSimulation {
				if err := stealth.TypeWithHumanBehavior(textArea, note); err != nil {
					return fmt.Errorf("failed to type note: %w", err)
				}
			} else {
				if err := textArea.Input(note); err != nil {
					return fmt.Errorf("failed to input note: %w", err)
				}
			}
		}
	}

	// Find and click send button
	sendButton, err := page.Element("button[aria-label='Send now']")
	if err != nil {
		// Try alternative selector
		sendButton, err = page.Element("button.artdeco-button--primary")
		if err != nil {
			return fmt.Errorf("send button not found")
		}
	}

	// Apply human-like mouse movement if enabled
	if cm.config.Stealth.EnableMouseSimulation {
		stealth.MoveMouseToElement(page, sendButton)
	}

	// Click send button
	if err := sendButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click send button: %w", err)
	}

	// Wait for confirmation
	time.Sleep(time.Second * 2)

	// Store the connection request
	if err := cm.storage.AddConnectionRequest(profileURL, note); err != nil {
		return fmt.Errorf("failed to store connection request: %w", err)
	}

	// Apply random delay to simulate human behavior
	if cm.config.Stealth.EnableRandomDelays {
		time.Sleep(stealth.RandomDelay(2000, 5000))
	}

	return nil
}

// isConnected checks if we're already connected to the profile
func (cm *ConnectManager) isConnected(page *rod.Page) bool {
	// Look for indicators that we're already connected
	selectors := []string{
		"button[aria-label*='Remove your connection']",
		"button[aria-label*='Message']",
		"span[aria-label*='Connected']",
	}

	for _, selector := range selectors {
		if _, err := page.Element(selector); err == nil {
			return true
		}
	}

	return false
}

// hasPendingRequest checks if there's already a pending connection request
func (cm *ConnectManager) hasPendingRequest(page *rod.Page) bool {
	// Look for indicators of a pending request
	selectors := []string{
		"button[aria-label*='Pending']",
		"button[aria-label*='Withdraw']",
		"span[aria-label*='Pending']",
	}

	for _, selector := range selectors {
		if _, err := page.Element(selector); err == nil {
			return true
		}
	}

	return false
}

// SendConnectionRequests sends connection requests to multiple profiles
func (cm *ConnectManager) SendConnectionRequests(profileURLs []string, noteTemplate string) error {
	for i, profileURL := range profileURLs {
		// Check daily limit before sending
		sentToday := cm.storage.GetSentConnectionRequestsCount()
		if sentToday >= cm.config.LinkedIn.MaxConnectionsPerDay {
			return fmt.Errorf("daily connection limit reached (%d)", cm.config.LinkedIn.MaxConnectionsPerDay)
		}

		// Personalize note if template is provided
		note := noteTemplate
		if note != "" {
			// In a real implementation, you would personalize the note based on profile data
			note = strings.ReplaceAll(note, "{firstName}", "there")
		}

		// Send connection request
		if err := cm.SendConnectionRequest(profileURL, note); err != nil {
			// Log error but continue with other profiles
			fmt.Printf("Failed to send connection request to %s: %v\n", profileURL, err)
		} else {
			fmt.Printf("Successfully sent connection request to %s\n", profileURL)
		}

		// Apply random delay between requests to simulate human behavior
		if cm.config.Stealth.EnableRandomDelays && i < len(profileURLs)-1 {
			// Longer delay between requests
			time.Sleep(stealth.RandomDelay(10000, 30000))
		}
	}

	return nil
}