// Package search handles LinkedIn profile searching functionality
package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// SearchResult represents a LinkedIn profile search result
type SearchResult struct {
	ProfileURL string `json:"profile_url"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Location   string `json:"location"`
}

// SearchCriteria defines the criteria for searching LinkedIn profiles
type SearchCriteria struct {
	Keywords    string `json:"keywords"`
	JobTitle    string `json:"job_title"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	Network     string `json:"network"` // "all", "connections", "second"
	Industry    string `json:"industry"`
	ServiceCategory string `json:"service_category"`
	PageLimit   int    `json:"page_limit"`
}

// SearchManager handles LinkedIn profile searching
type SearchManager struct {
	config  *config.Config
	browser *browser.BrowserManager
}

// NewSearchManager creates a new search manager
func NewSearchManager(cfg *config.Config, browser *browser.BrowserManager) *SearchManager {
	return &SearchManager{
		config:  cfg,
		browser: browser,
	}
}

// Search performs a LinkedIn search based on the provided criteria
func (sm *SearchManager) Search(criteria SearchCriteria) ([]*SearchResult, error) {
	// Build search URL
	searchURL, err := sm.buildSearchURL(criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to build search URL: %w", err)
	}

	// Navigate to search results page
	page, err := sm.browser.NewPage()
	if err != nil {
		return nil, fmt.Errorf("failed to create new page: %w", err)
	}

	if err := sm.browser.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to search page: %w", err)
	}

	// Wait for results to load
	time.Sleep(time.Second * 3)

	// Collect results from multiple pages
	var results []*SearchResult
	pageCount := 0
	maxPages := criteria.PageLimit
	if maxPages <= 0 {
		maxPages = 3 // Default to 3 pages if not specified
	}

	for {
		// Extract results from current page
		pageResults, err := sm.extractResultsFromPage(page)
		if err != nil {
			return nil, fmt.Errorf("failed to extract results from page: %w", err)
		}

		results = append(results, pageResults...)
		pageCount++

		// Check if we should continue to next page
		if pageCount >= maxPages {
			break
		}

		// Try to click next page button
		nextButton, err := page.Element("button[aria-label='Next']")
		if err != nil || nextButton == nil {
			// No more pages
			break
		}

		// Click next button
		if err := nextButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
			break
		}

		// Wait for page to load
		time.Sleep(time.Second * 3)
	}

	// Deduplicate results
	results = sm.deduplicateResults(results)

	return results, nil
}

// buildSearchURL constructs the LinkedIn search URL based on criteria
func (sm *SearchManager) buildSearchURL(criteria SearchCriteria) (string, error) {
	baseURL := "https://www.linkedin.com/search/results/people/"

	params := url.Values{}

	// Build keywords
	keywords := []string{}
	if criteria.Keywords != "" {
		keywords = append(keywords, criteria.Keywords)
	}
	if criteria.JobTitle != "" {
		keywords = append(keywords, fmt.Sprintf(`"%s"`, criteria.JobTitle))
	}
	if criteria.Company != "" {
		keywords = append(keywords, fmt.Sprintf(`"%s"`, criteria.Company))
	}

	if len(keywords) > 0 {
		params.Set("keywords", strings.Join(keywords, " "))
	}

	// Add location if specified
	if criteria.Location != "" {
		params.Set("geoUrn", criteria.Location) // This would need to be the geo URN, not the name
	}

	// Add network filter
	if criteria.Network != "" && criteria.Network != "all" {
		params.Set("network", strings.ToUpper(criteria.Network))
	}

	// Add industry if specified
	if criteria.Industry != "" {
		params.Set("industry", criteria.Industry)
	}

	// Add service category if specified
	if criteria.ServiceCategory != "" {
		params.Set("serviceCategory", criteria.ServiceCategory)
	}

	// Construct final URL
	fullURL := baseURL
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	return fullURL, nil
}

// extractResultsFromPage extracts search results from the current page
func (sm *SearchManager) extractResultsFromPage(page *rod.Page) ([]*SearchResult, error) {
	var results []*SearchResult

	// Find all profile containers
	profileContainers, err := page.Elements("ul li div div div ul li")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile containers: %w", err)
	}

	for _, container := range profileContainers {
		result, err := sm.extractResultFromContainer(container)
		if err != nil {
			// Skip containers that don't contain valid profile data
			continue
		}

		if result != nil {
			results = append(results, result)
		}
	}

	return results, nil
}

// extractResultFromContainer extracts a single search result from a profile container
func (sm *SearchManager) extractResultFromContainer(container *rod.Element) (*SearchResult, error) {
	// Find profile link
	linkElement, err := container.Element("a.app-aware-link")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile link: %w", err)
	}

	profileURL, err := linkElement.Attribute("href")
	if err != nil || profileURL == nil {
		return nil, fmt.Errorf("failed to get profile URL: %w", err)
	}

	// Clean up the URL to remove tracking parameters
	cleanURL := strings.Split(*profileURL, "?")[0]

	// Get name
	nameElement, err := container.Element("span[dir='ltr'] span[aria-hidden='true']")
	if err != nil {
		return nil, fmt.Errorf("failed to find name element: %w", err)
	}

	name, err := nameElement.Text()
	if err != nil {
		return nil, fmt.Errorf("failed to get name text: %w", err)
	}

	// Get title
	var title string
	titleElement, err := container.Element("div div div div div span span[aria-hidden='true']")
	if err == nil {
		title, _ = titleElement.Text()
	}

	// Get location
	var location string
	locationElement, err := container.Element("div div div div div span span[aria-hidden='true'] ~ span[aria-hidden='true']")
	if err == nil {
		location, _ = locationElement.Text()
	}

	result := &SearchResult{
		ProfileURL: cleanURL,
		Name:       strings.TrimSpace(name),
		Title:      strings.TrimSpace(title),
		Location:   strings.TrimSpace(location),
	}

	return result, nil
}

// deduplicateResults removes duplicate profiles from the results
func (sm *SearchManager) deduplicateResults(results []*SearchResult) []*SearchResult {
	seen := make(map[string]bool)
	var deduplicated []*SearchResult

	for _, result := range results {
		// Use profile URL as the unique identifier
		if !seen[result.ProfileURL] {
			seen[result.ProfileURL] = true
			deduplicated = append(deduplicated, result)
		}
	}

	return deduplicated
}

// FilterResults filters search results based on additional criteria
func (sm *SearchManager) FilterResults(results []*SearchResult, filterFunc func(*SearchResult) bool) []*SearchResult {
	var filtered []*SearchResult
	for _, result := range results {
		if filterFunc(result) {
			filtered = append(filtered, result)
		}
	}
	return filtered
}