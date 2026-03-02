package scraper

import "github.com/vi-vanhuy/stayx-scraper/internal/model"

// Scraper interface for all OTA scrapers
type Scraper interface {
	// Platform returns the platform name (booking, airbnb, agoda)
	Platform() string
	// CanHandle returns true if this scraper can handle the given URL
	CanHandle(url string) bool
	// Scrape extracts listing data from the given HTML
	Scrape(html string, sourceURL string) (*model.ScrapeResult, error)
}

// DetectPlatform returns the appropriate scraper for a URL
func DetectPlatform(url string, scrapers []Scraper) Scraper {
	for _, s := range scrapers {
		if s.CanHandle(url) {
			return s
		}
	}
	return nil
}
