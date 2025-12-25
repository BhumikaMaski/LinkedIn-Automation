package main

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	fmt.Println("Testing basic browser functionality...")

	// Create a launcher
	l := launcher.New()
	
	// Make sure it's not headless
	l.Headless(false)
	
	// Disable leakless to avoid antivirus issues
	l.Leakless(false)
	
	// Add flags for visibility
	l.Set("no-sandbox")
	l.Set("disable-dev-shm-usage")
	l.Set("disable-background-timer-throttling")
	
	fmt.Println("Launching browser...")
	url := l.MustLaunch()
	fmt.Printf("Browser launched. URL: %s\n", url)

	// Connect to the browser
	browser := rod.New().ControlURL(url).MustConnect()
	fmt.Println("Connected to browser")

	// Create a page
	page := browser.MustPage()
	fmt.Println("Page created")

	// Navigate to a site
	fmt.Println("Navigating to example.com...")
	page.MustNavigate("https://example.com")
	fmt.Println("Navigation complete")

	// Wait a bit so you can see it
	fmt.Println("Browser should now be visible. Waiting 20 seconds...")
	fmt.Println("Look for a Chrome window showing example.com")
	time.Sleep(20 * time.Second)

	// Clean up
	fmt.Println("Closing browser...")
	browser.MustClose()
	fmt.Println("Browser closed. Exiting.")
}