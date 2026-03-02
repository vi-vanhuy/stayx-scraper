package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/spf13/cobra"
	"github.com/vi-vanhuy/stayx-scraper/internal/browser"
	"github.com/vi-vanhuy/stayx-scraper/internal/model"
	"github.com/vi-vanhuy/stayx-scraper/internal/scraper"
)

func main() {
	var (
		outputFile     string
		downloadImages string
		pretty         bool
	)

	rootCmd := &cobra.Command{
		Use:   "stayx-scraper",
		Short: "StayX OTA Listing Scraper",
		Long:  "Scrape listing data from Booking.com, Airbnb, Agoda and output as StayX-compatible JSON",
	}

	scrapeCmd := &cobra.Command{
		Use:   "scrape [url]",
		Short: "Scrape a listing from an OTA platform",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			url := args[0]

			// Detect platform
			scrapers := []scraper.Scraper{
				scraper.NewBookingScraper(),
			}
			s := scraper.DetectPlatform(url, scrapers)
			if s == nil {
				return fmt.Errorf("unsupported platform. Supported: booking.com")
			}

			fmt.Fprintf(os.Stderr, "🔍 Detected platform: %s\n", s.Platform())
			fmt.Fprintf(os.Stderr, "🌐 Loading page...\n")

			// Launch browser (Playwright)
			b, err := browser.New()
			if err != nil {
				return fmt.Errorf("failed to start browser: %w", err)
			}
			defer b.Close()

			var html string
			var capturedImages []browser.DownloadedImage

			if downloadImages != "" {
				// Use image-capturing mode
				html, capturedImages, err = b.FetchPageWithImages(url, downloadImages)
			} else {
				html, err = b.FetchPage(url)
			}
			if err != nil {
				return fmt.Errorf("failed to fetch page: %w", err)
			}
			fmt.Fprintf(os.Stderr, "✅ Page loaded (%d bytes)\n", len(html))

			// Scrape
			fmt.Fprintf(os.Stderr, "🔧 Extracting data...\n")
			result, err := s.Scrape(html, url)
			if err != nil {
				return fmt.Errorf("scrape error: %w", err)
			}

			fmt.Fprintf(os.Stderr, "📋 Title: %s\n", result.Listing.Title)
			fmt.Fprintf(os.Stderr, "🏠 Type: %s\n", result.Listing.Type)
			fmt.Fprintf(os.Stderr, "🛏  Bedrooms: %d | 🚿 Bathrooms: %d | 🛌 Beds: %d\n", result.Listing.Bedrooms, result.Listing.Bathrooms, result.Listing.Beds)
			fmt.Fprintf(os.Stderr, "🖼  Images: %d (parsed)\n", len(result.Images))
			fmt.Fprintf(os.Stderr, "✨ Amenities: %d mapped\n", len(result.Listing.AmenityIDs))

			// Show bedroom details
			for _, br := range result.Listing.BedroomDetails {
				beds := ""
				for _, bed := range br.Beds {
					if beds != "" {
						beds += ", "
					}
					beds += fmt.Sprintf("%dx %s", bed.Quantity, bed.BedType)
				}
				fmt.Fprintf(os.Stderr, "   🛏  %s: %s\n", br.Name, beds)
			}

			// Save captured images from browser
			if downloadImages != "" && len(capturedImages) > 0 {
				fmt.Fprintf(os.Stderr, "📥 Saving %d captured images...\n", len(capturedImages))
				if err := os.MkdirAll(downloadImages, 0755); err != nil {
					return fmt.Errorf("create image dir: %w", err)
				}
				saveCapturedImages(capturedImages, downloadImages, result)
				fmt.Fprintf(os.Stderr, "✅ Images saved\n")
			}

			// Output JSON
			var jsonBytes []byte
			if pretty {
				jsonBytes, err = json.MarshalIndent(result, "", "  ")
			} else {
				jsonBytes, err = json.Marshal(result)
			}
			if err != nil {
				return fmt.Errorf("json encode: %w", err)
			}

			if outputFile != "" {
				if err := os.WriteFile(outputFile, jsonBytes, 0644); err != nil {
					return fmt.Errorf("write file: %w", err)
				}
				fmt.Fprintf(os.Stderr, "💾 Saved to %s\n", outputFile)
			} else {
				fmt.Println(string(jsonBytes))
			}

			return nil
		},
	}

	scrapeCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output JSON file path")
	scrapeCmd.Flags().StringVarP(&downloadImages, "download-images", "d", "", "Download images to directory")
	scrapeCmd.Flags().BoolVarP(&pretty, "pretty", "p", true, "Pretty print JSON output")

	rootCmd.AddCommand(scrapeCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// saveCapturedImages saves browser-captured images and updates result with local paths
func saveCapturedImages(images []browser.DownloadedImage, dir string, result *model.ScrapeResult) {
	idRe := regexp.MustCompile(`/(\d{6,})\.`)

	for i, img := range images {
		// Determine extension from URL
		ext := ".jpg"
		if contains(img.URL, ".webp") {
			ext = ".webp"
		} else if contains(img.URL, ".png") {
			ext = ".png"
		}

		// Extract image ID for naming
		filename := fmt.Sprintf("image_%03d%s", i+1, ext)
		if m := idRe.FindStringSubmatch(img.URL); len(m) > 1 {
			filename = fmt.Sprintf("%s%s", m[1], ext)
		}

		path := filepath.Join(dir, filename)
		if err := os.WriteFile(path, img.Data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "  ⚠ Failed to save: %s\n", filename)
			continue
		}
		fmt.Fprintf(os.Stderr, "  ✓ %s (%d KB)\n", filename, len(img.Data)/1024)

		// Update result images with local path
		for j := range result.Images {
			if contains(result.Images[j].URL, filename[:len(filename)-len(ext)]) {
				result.Images[j].LocalPath = path
			}
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
