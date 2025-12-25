// Package browser provides browser automation functionality using the Rod library
package browser

import (
	"context"
	"fmt"
	"time"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/stealth"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// BrowserManager handles browser lifecycle and operations
type BrowserManager struct {
	browser *rod.Browser
	page    *rod.Page
	config  *config.Config
}

// NewBrowserManager creates a new browser manager instance
func NewBrowserManager(cfg *config.Config) *BrowserManager {
	return &BrowserManager{
		config: cfg,
	}
}

// StartBrowser initializes and starts the browser
func (bm *BrowserManager) StartBrowser() error {
	// Create a launcher for the browser
	l := launcher.New()

	// Log browser configuration
	fmt.Printf("Browser configuration - Headless: %t\n", bm.config.Browser.Headless)
	
	// Set headless mode based on config
	if bm.config.Browser.Headless {
		l.Headless(true)
		fmt.Println("Setting browser to headless mode")
	} else {
		l.Headless(false)
		fmt.Println("Setting browser to visible (headful) mode")
	}

	// Disable leakless mode to avoid antivirus issues
	l.Leakless(false)
	fmt.Println("Leakless mode disabled")

	// Set additional flags to ensure visibility
	l.Set("no-sandbox")
	l.Set("disable-dev-shm-usage")
	l.Set("disable-background-timer-throttling")
	l.Set("disable-renderer-backgrounding")
	l.Set("disable-backgrounding-occluded-windows")
	l.Set("disable-background-networking")
	l.Set("disable-default-apps")
	l.Set("disable-extensions")
	l.Set("disable-sync")
	l.Set("metrics-recording-only")
	l.Set("safebrowsing-disable-auto-update")
	l.Set("no-first-run")
	l.Set("no-ping")
	l.Set("window-position", "0,0")
	l.Set("window-size", "1200,800")
	fmt.Println("Additional browser flags set")

	// Launch the browser
	fmt.Println("Launching browser...")
	browserURL := l.MustLaunch()
	fmt.Printf("Browser launched successfully. Control URL: %s\n", browserURL)

	// Connect to the browser
	fmt.Println("Connecting to browser...")
	bm.browser = rod.New().ControlURL(browserURL).MustConnect()
	fmt.Println("Connected to browser successfully")

	// Apply stealth techniques
	fmt.Println("Applying stealth techniques...")
	if err := bm.applyStealth(); err != nil {
		return fmt.Errorf("failed to apply stealth techniques: %w", err)
	}
	fmt.Println("Stealth techniques applied successfully")

	return nil
}

// applyStealth applies various stealth techniques to the browser
func (bm *BrowserManager) applyStealth() error {
	// Get the browser instance
	browser := bm.browser

	// Create a page to apply settings
	fmt.Println("Creating browser page...")
	page := browser.MustPage()
	fmt.Println("Browser page created successfully")

	// Set viewport size
	fmt.Printf("Setting viewport size to %dx%d\n", bm.config.Browser.ViewportWidth, bm.config.Browser.ViewportHeight)
	err := page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:  bm.config.Browser.ViewportWidth,
		Height: bm.config.Browser.ViewportHeight,
	})
	if err != nil {
		return fmt.Errorf("failed to set viewport: %w", err)
	}
	fmt.Println("Viewport size set successfully")

	// Set user agent
	fmt.Printf("Setting user agent: %s\n", bm.config.Browser.UserAgent)
	err = page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: bm.config.Browser.UserAgent,
	})
	if err != nil {
		return fmt.Errorf("failed to set user agent: %w", err)
	}
	fmt.Println("User agent set successfully")

	bm.page = page
	return nil
}

// NewPage creates a new browser page
func (bm *BrowserManager) NewPage() (*rod.Page, error) {
	if bm.browser == nil {
		return nil, fmt.Errorf("browser not initialized")
	}

	fmt.Println("Creating new browser page...")
	page := bm.browser.MustPage()
	fmt.Println("New browser page created successfully")
	bm.page = page
	return page, nil
}

// Navigate navigates to the specified URL
func (bm *BrowserManager) Navigate(url string) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	fmt.Printf("Navigating to URL: %s\n", url)
	
	// Apply human-like delays if enabled
	if bm.config.Stealth.EnableRandomDelays {
		delay := stealth.RandomDelay(1000, 3000)
		fmt.Printf("Applying random delay: %v\n", delay)
		time.Sleep(delay)
	}

	err := bm.page.Navigate(url)
	if err != nil {
		return fmt.Errorf("failed to navigate to %s: %w", url, err)
	}
	
	fmt.Printf("Successfully navigated to URL: %s\n", url)
	return nil
}

// CloseBrowser closes the browser
func (bm *BrowserManager) CloseBrowser() error {
	if bm.browser != nil {
		fmt.Println("Closing browser...")
		err := bm.browser.Close()
		if err != nil {
			return err
		}
		fmt.Println("Browser closed successfully")
		return nil
	}
	return nil
}

// GetCurrentPage returns the current active page
func (bm *BrowserManager) GetCurrentPage() *rod.Page {
	return bm.page
}

// Wait waits for a selector to appear on the page
func (bm *BrowserManager) Wait(selector string) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	_, err := bm.page.Element(selector)
	return err
}

// Click clicks on an element identified by selector
func (bm *BrowserManager) Click(selector string) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	// Apply human-like mouse movement if enabled
	if bm.config.Stealth.EnableMouseSimulation {
		element, err := bm.page.Element(selector)
		if err != nil {
			return err
		}
		
		// Simulate human-like mouse movement
		stealth.MoveMouseToElement(bm.page, element)
	}

	element, err := bm.page.Element(selector)
	if err != nil {
		return err
	}

	// Apply human-like delays if enabled
	if bm.config.Stealth.EnableRandomDelays {
		time.Sleep(stealth.RandomDelay(200, 1000))
	}

	return element.Click(proto.InputMouseButtonLeft, 1)
}

// Type types text into an element identified by selector
func (bm *BrowserManager) Type(selector, text string) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	element, err := bm.page.Element(selector)
	if err != nil {
		return err
	}

	// Apply human-like typing simulation if enabled
	if bm.config.Stealth.EnableTypingSimulation {
		return stealth.TypeWithHumanBehavior(element, text)
	}

	return element.Input(text)
}

// Screenshot takes a screenshot of the current page
func (bm *BrowserManager) Screenshot(filename string) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	_, err := bm.page.Screenshot(true, &proto.PageCaptureScreenshot{})
	return err
}

// Evaluate evaluates JavaScript in the browser context
func (bm *BrowserManager) Evaluate(js string) (interface{}, error) {
	if bm.page == nil {
		return nil, fmt.Errorf("no active page")
	}

	return bm.page.Eval(js)
}

// WaitWithTimeout waits for a selector with a timeout
func (bm *BrowserManager) WaitWithTimeout(selector string, timeout time.Duration) error {
	if bm.page == nil {
		return fmt.Errorf("no active page")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return bm.page.Context(ctx).WaitElementsMoreThan(selector, 0)
}