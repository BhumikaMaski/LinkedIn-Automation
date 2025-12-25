// Package messaging handles sending messages to LinkedIn connections
package messaging

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/storage"
	"linkedin-automation/internal/stealth"

	"github.com/go-rod/rod/lib/proto"
)

// MessageManager handles sending messages to LinkedIn connections
type MessageManager struct {
	config  *config.Config
	browser *browser.BrowserManager
	storage *storage.StorageManager
}

// NewMessageManager creates a new message manager
func NewMessageManager(cfg *config.Config, browser *browser.BrowserManager, storage *storage.StorageManager) *MessageManager {
	return &MessageManager{
		config:  cfg,
		browser: browser,
		storage: storage,
	}
}

// SendMessage sends a message to a connection
func (mm *MessageManager) SendMessage(recipientURL, message string) error {
	// Navigate to messaging page
	messagingURL := "https://www.linkedin.com/messaging/"
	
	page, err := mm.browser.NewPage()
	if err != nil {
		return fmt.Errorf("failed to create new page: %w", err)
	}

	if err := mm.browser.Navigate(messagingURL); err != nil {
		return fmt.Errorf("failed to navigate to messaging page: %w", err)
	}

	// Wait for page to load
	time.Sleep(time.Second * 3)

	// Find and click the new message button
	newMessageButton, err := page.Element("button[data-control-name='compose_message']")
	if err != nil {
		// Try alternative selector
		newMessageButton, err = page.Element("button[aria-label='Write a message']")
		if err != nil {
			return fmt.Errorf("new message button not found")
		}
	}

	// Apply human-like mouse movement if enabled
	if mm.config.Stealth.EnableMouseSimulation {
		stealth.MoveMouseToElement(page, newMessageButton)
	}

	// Click new message button
	if err := newMessageButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click new message button: %w", err)
	}

	// Wait for compose window to appear
	time.Sleep(time.Second * 2)

	// Navigate to recipient's profile
	if err := mm.browser.Navigate(recipientURL); err != nil {
		return fmt.Errorf("failed to navigate to recipient profile: %w", err)
	}

	// Wait for page to load
	time.Sleep(time.Second * 3)

	// Find and click message button
	messageButton, err := page.Element("button[aria-label*='Message']")
	if err != nil {
		// Try alternative selectors
		messageButton, err = page.Element("button.pvs-profile-actions__action[aria-label*='Message']")
		if err != nil {
			// Try another alternative
			messageButton, err = page.Element("button.artdeco-button[aria-label*='Message']")
			if err != nil {
				return fmt.Errorf("message button not found on profile page")
			}
		}
	}

	// Apply human-like mouse movement if enabled
	if mm.config.Stealth.EnableMouseSimulation {
		stealth.MoveMouseToElement(page, messageButton)
	}

	// Click message button
	if err := messageButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click message button: %w", err)
	}

	// Wait for message composer to appear
	time.Sleep(time.Second * 2)

	// Find message text area
	textArea, err := page.Element("div[contenteditable='true'][data-auto-focus='true']")
	if err != nil {
		// Try alternative selector
		textArea, err = page.Element("textarea[name='message']")
		if err != nil {
			return fmt.Errorf("message text area not found: %w", err)
		}
	}

	// Apply human-like typing if enabled
	if mm.config.Stealth.EnableTypingSimulation {
		if err := stealth.TypeWithHumanBehavior(textArea, message); err != nil {
			return fmt.Errorf("failed to type message: %w", err)
		}
	} else {
		if err := textArea.Input(message); err != nil {
			return fmt.Errorf("failed to input message: %w", err)
		}
	}

	// Find and click send button
	sendButton, err := page.Element("button[aria-label='Send']")
	if err != nil {
		// Try alternative selector
		sendButton, err = page.Element("button[type='submit']")
		if err != nil {
			return fmt.Errorf("send button not found")
		}
	}

	// Apply human-like mouse movement if enabled
	if mm.config.Stealth.EnableMouseSimulation {
		stealth.MoveMouseToElement(page, sendButton)
	}

	// Click send button
	if err := sendButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click send button: %w", err)
	}

	// Wait for confirmation
	time.Sleep(time.Second * 2)

	// Store the message
	if err := mm.storage.AddMessage(recipientURL, message); err != nil {
		return fmt.Errorf("failed to store message: %w", err)
	}

	// Apply random delay to simulate human behavior
	if mm.config.Stealth.EnableRandomDelays {
		time.Sleep(stealth.RandomDelay(2000, 5000))
	}

	return nil
}

// SendMessages sends messages to multiple connections
func (mm *MessageManager) SendMessages(recipientURLs []string, messageTemplate string) error {
	for i, recipientURL := range recipientURLs {
		// Personalize message if template is provided
		message := messageTemplate
		if message != "" {
			// In a real implementation, you would personalize the message based on recipient data
			message = strings.ReplaceAll(message, "{firstName}", "there")
		}

		// Send message
		if err := mm.SendMessage(recipientURL, message); err != nil {
			// Log error but continue with other recipients
			fmt.Printf("Failed to send message to %s: %v\n", recipientURL, err)
		} else {
			fmt.Printf("Successfully sent message to %s\n", recipientURL)
		}

		// Apply random delay between messages to simulate human behavior
		if mm.config.Stealth.EnableRandomDelays && i < len(recipientURLs)-1 {
			// Longer delay between messages
			time.Sleep(stealth.RandomDelay(15000, 45000))
		}
	}

	return nil
}

// GetMessageTemplates returns predefined message templates
func (mm *MessageManager) GetMessageTemplates() map[string]string {
	return map[string]string{
		"follow_up": "Hi {firstName}, thanks for connecting! I'm interested in learning more about your work in {industry}. Would you be open to a brief chat?",
		"thank_you": "Hi {firstName}, thank you for accepting my connection request. I look forward to connecting with you!",
		"collaboration": "Hi {firstName}, I came across your profile and was impressed by your work. I'm working on {project} and thought you might be interested in collaborating.",
	}
}