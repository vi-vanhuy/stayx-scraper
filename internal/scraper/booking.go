package scraper

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/vi-vanhuy/stayx-scraper/internal/mapper"
	"github.com/vi-vanhuy/stayx-scraper/internal/model"
)

// BookingScraper implements Scraper for Booking.com
type BookingScraper struct{}

func NewBookingScraper() *BookingScraper {
	return &BookingScraper{}
}

func (s *BookingScraper) Platform() string { return "booking.com" }

func (s *BookingScraper) CanHandle(url string) bool {
	return strings.Contains(url, "booking.com")
}

// jsonLDHotel represents the JSON-LD Hotel data embedded in Booking pages
type jsonLDHotel struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Address     struct {
		Street  string `json:"streetAddress"`
		City    string `json:"addressLocality"`
		Region  string `json:"addressRegion"`
		Country string `json:"addressCountry"`
	} `json:"address"`
	Geo struct {
		Lat float64 `json:"latitude"`
		Lng float64 `json:"longitude"`
	} `json:"geo"`
	Image         interface{} `json:"image"` // can be string or []string
	StarRating    interface{} `json:"starRating"`
	NumberOfRooms int         `json:"numberOfRooms"`
}

func (s *BookingScraper) Scrape(html string, sourceURL string) (*model.ScrapeResult, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	result := &model.ScrapeResult{
		Source:    s.Platform(),
		SourceURL: sourceURL,
		ScrapedAt: time.Now().UTC().Format(time.RFC3339),
	}

	// 1. Try JSON-LD structured data first
	s.parseJSONLD(doc, result)

	// 2. Parse HTML for additional data
	s.parseTitle(doc, result)
	s.parseImages(doc, result)
	s.parseAmenities(doc, result)
	s.parsePolicies(doc, result)
	s.parseRoomInfo(doc, result)
	s.parseDescription(doc, result)
	s.parseBedrooms(doc, result)
	s.parsePricing(doc, result)

	// 3. Detect listing type from title
	result.Listing.Type = detectListingType(result.Listing.Title)

	// 4. Deduplicate images (keep unique base images, highest res)
	result.Images = deduplicateImages(result.Images)

	// 5. Auto-compute total beds from bedroom details
	if len(result.Listing.BedroomDetails) > 0 {
		totalBeds := 0
		for _, br := range result.Listing.BedroomDetails {
			for _, bed := range br.Beds {
				totalBeds += bed.Quantity
			}
		}
		result.Listing.Beds = totalBeds
	}

	return result, nil
}

func (s *BookingScraper) parseJSONLD(doc *goquery.Document, result *model.ScrapeResult) {
	doc.Find(`script[type="application/ld+json"]`).Each(func(i int, sel *goquery.Selection) {
		text := sel.Text()

		// Try to parse as Hotel
		var hotel jsonLDHotel
		if err := json.Unmarshal([]byte(text), &hotel); err == nil && hotel.Name != "" {
			result.Listing.Title = hotel.Name
			result.Listing.Description = hotel.Description
			result.Listing.Latitude = hotel.Geo.Lat
			result.Listing.Longitude = hotel.Geo.Lng

			// Build address
			parts := []string{}
			if hotel.Address.Street != "" {
				parts = append(parts, hotel.Address.Street)
			}
			if hotel.Address.City != "" {
				parts = append(parts, hotel.Address.City)
			}
			if hotel.Address.Region != "" {
				parts = append(parts, hotel.Address.Region)
			}
			result.Listing.Address = strings.Join(parts, ", ")

			// Parse images from JSON-LD
			switch v := hotel.Image.(type) {
			case string:
				result.Images = append(result.Images, model.Image{URL: v, Order: 1})
			case []interface{}:
				for idx, img := range v {
					if imgStr, ok := img.(string); ok {
						result.Images = append(result.Images, model.Image{URL: imgStr, Order: idx + 1})
					}
				}
			}
		}
	})
}

func (s *BookingScraper) parseTitle(doc *goquery.Document, result *model.ScrapeResult) {
	if result.Listing.Title != "" {
		return // Already parsed from JSON-LD
	}
	// Fallback selectors
	selectors := []string{
		"h2.pp-header__title",
		"h2#hp_hotel_name",
		"h1.hotel-name",
		"h2.d2fee87262",
	}
	for _, sel := range selectors {
		if title := strings.TrimSpace(doc.Find(sel).First().Text()); title != "" {
			result.Listing.Title = title
			return
		}
	}
}

func (s *BookingScraper) parseImages(doc *goquery.Document, result *model.ScrapeResult) {
	seen := make(map[string]bool)
	// Mark existing images as seen
	for _, img := range result.Images {
		seen[img.URL] = true
	}
	order := len(result.Images) + 1

	// Broad image selectors for Booking.com (EN + VN pages)
	doc.Find(`a.bh-photo-grid-item img, div.hotel-photos img, img.hotel_image, div[data-testid="property-gallery-image-container"] img, img[data-testid="hero-banner-image"], .bh-photo-grid img, a[data-thumb-url], img.d2uyg4`).Each(func(i int, sel *goquery.Selection) {
		// Try multiple src attrs
		for _, attr := range []string{"data-highres", "data-src", "data-thumb-url", "src"} {
			imgURL, exists := sel.Attr(attr)
			if exists && imgURL != "" && strings.Contains(imgURL, "bstatic.com") {
				imgURL = upgradeBookingImageURL(imgURL)
				if !seen[imgURL] {
					seen[imgURL] = true
					result.Images = append(result.Images, model.Image{URL: imgURL, Order: order})
					order++
				}
				break
			}
		}
	})

	// Also extract from <a> tags with data-thumb-url (gallery thumbnails)
	doc.Find(`a[data-thumb-url]`).Each(func(i int, sel *goquery.Selection) {
		if thumbURL, exists := sel.Attr("data-thumb-url"); exists && thumbURL != "" {
			imgURL := upgradeBookingImageURL(thumbURL)
			if !seen[imgURL] {
				seen[imgURL] = true
				result.Images = append(result.Images, model.Image{URL: imgURL, Order: order})
				order++
			}
		}
	})

	// Extract image URLs from inline scripts/JSON data
	doc.Find(`script`).Each(func(i int, sel *goquery.Selection) {
		text := sel.Text()
		// Look for booking image CDN patterns
		re := regexp.MustCompile(`https://cf\.bstatic\.com/xdata/images/hotel/[^"'\s]+\.(?:jpg|webp|png)`)
		matches := re.FindAllString(text, -1)
		for _, m := range matches {
			imgURL := upgradeBookingImageURL(m)
			if !seen[imgURL] {
				seen[imgURL] = true
				result.Images = append(result.Images, model.Image{URL: imgURL, Order: order})
				order++
			}
		}
	})
}

func (s *BookingScraper) parseAmenities(doc *goquery.Document, result *model.ScrapeResult) {
	var amenityNames []string

	// Comprehensive selectors for Booking.com amenities
	selectors := []string{
		// Popular facilities
		"div.hp_desc_important_facilities span",
		"div.important_facility span",
		// Facility groups (tiện nghi tab)
		"div[data-testid='property-section--content'] li span",
		"div.facilitiesChecklist li span",
		"div.facilitiesChecklist li",
		".bui-list__description",
		// Property highlights
		"div[data-testid='property-highlights'] span",
		// Hotel facilities section
		"div.hp--facility_group li span.bui-list__description",
		"div.hp--facility_group li",
		// Room facilities
		"div[data-testid='facility-group'] li span",
		"div[data-testid='facility-group'] li",
		// Generic facility items
		"div.hotel-facilities-group li span",
		"div.hotel-facilities-group li",
		"div#hp_facilities_box li span",
		"div#hp_facilities_box li",
		"div.hotel_desc_wrapper li",
	}

	seen := make(map[string]bool)
	for _, sel := range selectors {
		doc.Find(sel).Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			// Clean up text: remove "Phụ phí", extra whitespace
			text = strings.Split(text, "[")[0]
			text = strings.TrimSpace(text)
			if text != "" && len(text) > 1 && len(text) < 100 && !seen[text] {
				seen[text] = true
				amenityNames = append(amenityNames, text)
			}
		})
	}

	// Comprehensive keyword detection for VN + EN Booking pages
	pageText := strings.ToLower(doc.Text())
	autoDetect := map[string]string{
		// Internet
		"wifi miễn phí": "wifi miễn phí", "free wifi": "free wifi", "wi-fi": "wi-fi miễn phí",
		// Parking
		"chỗ đỗ xe miễn phí": "chỗ đỗ xe miễn phí", "đỗ xe miễn phí": "đỗ xe miễn phí",
		"free parking": "free parking", "chỗ đậu xe": "chỗ đậu xe",
		// Climate
		"điều hòa nhiệt độ": "điều hòa nhiệt độ", "điều hòa": "điều hòa", "air conditioning": "air conditioning",
		// Kitchen
		"bếp chung": "bếp chung", "nhà bếp": "nhà bếp", "kitchen": "kitchen",
		"tủ lạnh": "tủ lạnh", "ấm đun nước": "ấm đun nước", "lò vi sóng": "lò vi sóng",
		// TV/Media
		"tv màn hình phẳng": "tv màn hình phẳng", "flat-screen tv": "flat-screen tv",
		"truyền hình cáp": "truyền hình cáp", "netflix": "streaming",
		// Bathroom
		"vòi sen": "vòi sen", "bồn tắm": "bồn tắm", "máy sấy tóc": "máy sấy tóc",
		"phòng tắm riêng": "phòng tắm riêng", "khăn tắm": "khăn tắm",
		"giấy vệ sinh": "giấy vệ sinh", "dép": "dép", "đồ vệ sinh cá nhân miễn phí": "đồ vệ sinh cá nhân miễn phí",
		// Bedroom
		"tủ quần áo": "tủ quần áo", "ra trải giường": "ra trải giường",
		"giường cực dài": "giường cực dài",
		// Outdoor
		"sân thượng": "sân thượng", "ban công": "ban công", "sân vườn": "sân vườn",
		"balcony": "balcony", "terrace": "terrace", "garden": "garden",
		// Views
		"view biển": "view biển", "sea view": "sea view", "nhìn ra biển": "sea view",
		"view núi": "view núi", "mountain view": "mountain view",
		// Pool
		"bể bơi": "bể bơi", "hồ bơi": "hồ bơi", "swimming pool": "swimming pool",
		// Services
		"dọn phòng hàng ngày": "dọn phòng hàng ngày", "dịch vụ phòng": "dịch vụ phòng",
		"thang máy": "thang máy", "lễ tân 24 giờ": "lễ tân 24 giờ",
		"giặt ủi": "giặt ủi", "giặt khô": "giặt khô", "giữ hành lí": "giữ hành lí",
		"dịch vụ đưa đón": "dịch vụ đưa đón", "đón sân bay": "đón sân bay",
		// Safety
		"bình chữa cháy": "bình chữa cháy", "thiết bị báo cháy": "thiết bị báo cháy",
		"camera an ninh": "camera an ninh", "cctv": "hệ thống cctv",
		"khóa điện tử": "khóa điện tử", "ổ khóa mở bằng thẻ": "ổ khóa mở bằng thẻ",
		"bảo vệ 24/7": "bảo vệ 24/7", "báo động an ninh": "báo động an ninh",
		// Misc
		"két an toàn": "két an toàn", "safe": "safe", "két sắt": "két sắt",
		"máy giặt": "máy giặt", "bbq": "bbq",
		"phòng không hút thuốc":   "phòng không hút thuốc",
		"hệ thống cách âm":        "hệ thống cách âm",
		"cửa an toàn cho trẻ nhỏ": "cửa an toàn cho trẻ nhỏ",
	}
	for keyword, amenityName := range autoDetect {
		if strings.Contains(pageText, keyword) && !seen[amenityName] {
			seen[amenityName] = true
			amenityNames = append(amenityNames, amenityName)
		}
	}

	result.Listing.AmenityIDs = mapper.MapAmenities(amenityNames)
}

func (s *BookingScraper) parsePricing(doc *goquery.Document, result *model.ScrapeResult) {
	pageText := doc.Text()

	var allPrices []float64
	seen := make(map[float64]bool)

	// Strategy 0: Read browser-injected price data (from injectPriceData JS)
	doc.Find("#stayx-extracted-prices").Each(func(i int, sel *goquery.Selection) {
		if priceJSON, exists := sel.Attr("data-prices"); exists {
			// Parse JSON array of numbers: [450000, 650000, ...]
			priceJSON = strings.TrimSpace(priceJSON)
			if strings.HasPrefix(priceJSON, "[") {
				// Simple JSON number array parse
				priceJSON = strings.Trim(priceJSON, "[]")
				for _, numStr := range strings.Split(priceJSON, ",") {
					numStr = strings.TrimSpace(numStr)
					if price := parseVNDNumber(numStr); price >= 100000 && !seen[price] {
						seen[price] = true
						allPrices = append(allPrices, price)
					}
				}
			}
		}
	})

	// Strategy 1: Extract from Booking price display elements (rendered HTML)
	priceSelectors := []string{
		"span.prco-valign-middle-helper",
		"span[data-testid='price-and-discounted-price']",
		"div.bui-price-display__value",
		"td.bui-table__cell span.prco-text-nowrap-helper",
		"span.bui-f-font-display_two",
		"div.prco-inline-block-maker-helper",
	}

	for _, sel := range priceSelectors {
		doc.Find(sel).Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			price := extractVNDPrice(text)
			if price >= 100000 && !seen[price] { // min 100k VND
				seen[price] = true
				allPrices = append(allPrices, price)
			}
		})
	}

	// Strategy 2: Regex on page text for VND prices
	// Match: "VND 1.234.567", "1.234.567 ₫", "VND\u00a01.234.567"
	priceRe := regexp.MustCompile(`(?:VND|₫)\s*([\d.]+[\d])|` +
		`([\d.]+[\d])\s*(?:VND|₫)`)
	matches := priceRe.FindAllStringSubmatch(pageText, -1)
	for _, m := range matches {
		numStr := m[1]
		if numStr == "" {
			numStr = m[2]
		}
		price := parseVNDNumber(numStr)
		if price >= 100000 && !seen[price] {
			seen[price] = true
			allPrices = append(allPrices, price)
		}
	}

	// Use lowest price as weekday base
	if len(allPrices) > 0 {
		minPrice := allPrices[0]
		for _, p := range allPrices[1:] {
			if p < minPrice {
				minPrice = p
			}
		}
		result.Listing.PublicPrice = minPrice
	}
}

// extractVNDPrice extracts a numeric price from a VND price string
func extractVNDPrice(text string) float64 {
	// Remove currency symbols and whitespace
	text = strings.ReplaceAll(text, "VND", "")
	text = strings.ReplaceAll(text, "₫", "")
	text = strings.ReplaceAll(text, "\u00a0", "") // non-breaking space
	text = strings.TrimSpace(text)
	return parseVNDNumber(text)
}

// parseVNDNumber parses "1.234.567" or "1,234,567" to float64
func parseVNDNumber(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	// VND uses dot as thousand separator
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return n
}

func (s *BookingScraper) parsePolicies(doc *goquery.Document, result *model.ScrapeResult) {
	pageText := doc.Text()

	// Check-in / Check-out times
	ciRe := regexp.MustCompile(`(?i)check-?in.*?(\d{1,2}:\d{2})`)
	coRe := regexp.MustCompile(`(?i)check-?out.*?(\d{1,2}:\d{2})`)

	if m := ciRe.FindStringSubmatch(pageText); len(m) > 1 {
		result.Listing.CheckInFrom = m[1]
	}
	if m := coRe.FindStringSubmatch(pageText); len(m) > 1 {
		result.Listing.CheckOutTo = m[1]
	}

	// Policies detection
	lower := strings.ToLower(pageText)
	petsAllowed := strings.Contains(lower, "pets allowed") || strings.Contains(lower, "pets are allowed")
	result.Listing.PetsAllowed = &petsAllowed

	smokingAllowed := !strings.Contains(lower, "no smoking") && !strings.Contains(lower, "non-smoking")
	result.Listing.SmokingAllowed = &smokingAllowed
}

func (s *BookingScraper) parseRoomInfo(doc *goquery.Document, result *model.ScrapeResult) {
	pageText := doc.Text()

	// Extract bedrooms count
	bedroomRe := regexp.MustCompile(`(\d+)\s*(?:bedroom|phòng ngủ)`)
	if m := bedroomRe.FindStringSubmatch(strings.ToLower(pageText)); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && result.Listing.Bedrooms == 0 {
			result.Listing.Bedrooms = n
		}
	}

	// Extract bathrooms count
	bathroomRe := regexp.MustCompile(`(\d+)\s*(?:bathroom|phòng tắm)`)
	if m := bathroomRe.FindStringSubmatch(strings.ToLower(pageText)); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && result.Listing.Bathrooms == 0 {
			result.Listing.Bathrooms = n
		}
	}

	// Extract capacity
	capacityRe := regexp.MustCompile(`(\d+)\s*(?:guest|khách|người)`)
	if m := capacityRe.FindStringSubmatch(strings.ToLower(pageText)); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && result.Listing.Capacity == 0 {
			result.Listing.Capacity = n
		}
	}

	// Extract area
	areaRe := regexp.MustCompile(`(\d+)\s*(?:m²|m2|sqm)`)
	if m := areaRe.FindStringSubmatch(pageText); len(m) > 1 {
		if n, err := strconv.ParseFloat(m[1], 64); err == nil {
			result.Listing.AreaSqm = n
		}
	}

	// Set toilets = bathrooms if not found
	if result.Listing.Toilets == 0 && result.Listing.Bathrooms > 0 {
		result.Listing.Toilets = result.Listing.Bathrooms
	}
}

func (s *BookingScraper) parseDescription(doc *goquery.Document, result *model.ScrapeResult) {
	if result.Listing.Description != "" {
		return
	}
	selectors := []string{
		"div#property_description_content p",
		"div[data-testid='property-description'] p",
		"div.hotel_description_wrapper_exp p",
	}
	for _, sel := range selectors {
		var parts []string
		doc.Find(sel).Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if text != "" {
				parts = append(parts, text)
			}
		})
		if len(parts) > 0 {
			result.Listing.Description = strings.Join(parts, "\n")
			return
		}
	}
}

// upgradeBookingImageURL converts thumbnail URLs to high-res
func upgradeBookingImageURL(url string) string {
	// Replace size parameters in Booking CDN URLs
	// e.g., max300 → max1024, square60 → max1024
	re := regexp.MustCompile(`/max\d+/|/square\d+/`)
	return re.ReplaceAllString(url, "/max1024x768/")
}

// detectListingType guesses the StayX type from listing title
func detectListingType(title string) string {
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "villa") || strings.Contains(lower, "biệt thự"):
		return "villa"
	case strings.Contains(lower, "penthouse"):
		return "penthouse"
	case strings.Contains(lower, "studio"):
		return "studio"
	case strings.Contains(lower, "suite"):
		return "suite"
	case strings.Contains(lower, "apartment") || strings.Contains(lower, "căn hộ"):
		return "apartment"
	case strings.Contains(lower, "house") || strings.Contains(lower, "nhà"):
		return "house"
	default:
		return "room"
	}
}

// parseBedrooms extracts bedroom/bed details from Booking.com pages
func (s *BookingScraper) parseBedrooms(doc *goquery.Document, result *model.ScrapeResult) {
	pageText := doc.Text()

	// Find all "Phòng ngủ N" positions and extract bed info between them
	bedroomPosRe := regexp.MustCompile(`(?i)Phòng ngủ\s*(\d+)`)
	locs := bedroomPosRe.FindAllStringSubmatchIndex(pageText, -1)

	seen := make(map[string]bool)
	for i, loc := range locs {
		bedroomNum := pageText[loc[2]:loc[3]]
		if seen[bedroomNum] {
			continue
		}

		// Capture text from after this match to the next bedroom marker (or +300 chars)
		start := loc[1]
		end := start + 300
		if i+1 < len(locs) {
			nextStart := locs[i+1][0]
			if nextStart-start < 300 {
				end = nextStart
			}
		}
		if end > len(pageText) {
			end = len(pageText)
		}

		bedLine := pageText[start:end]
		beds := parseBedLine(bedLine)

		if len(beds) > 0 {
			seen[bedroomNum] = true
			order, _ := strconv.Atoi(bedroomNum)
			result.Listing.BedroomDetails = append(result.Listing.BedroomDetails, model.BedroomDetail{
				Name:  "Phòng ngủ " + bedroomNum,
				Order: order,
				Beds:  beds,
			})
		}
	}

	// Fallback: English "Bedroom N" pattern
	if len(result.Listing.BedroomDetails) == 0 {
		engLocs := regexp.MustCompile(`(?i)Bedroom\s*(\d+)`).FindAllStringSubmatchIndex(pageText, -1)
		for i, loc := range engLocs {
			bedroomNum := pageText[loc[2]:loc[3]]
			if seen[bedroomNum] {
				continue
			}
			start := loc[1]
			end := start + 300
			if i+1 < len(engLocs) && engLocs[i+1][0]-start < 300 {
				end = engLocs[i+1][0]
			}
			if end > len(pageText) {
				end = len(pageText)
			}
			beds := parseBedLine(pageText[start:end])
			if len(beds) > 0 {
				seen[bedroomNum] = true
				order, _ := strconv.Atoi(bedroomNum)
				result.Listing.BedroomDetails = append(result.Listing.BedroomDetails, model.BedroomDetail{
					Name:  "Phòng ngủ " + bedroomNum,
					Order: order,
					Beds:  beds,
				})
			}
		}
	}
}

// parseBedLine extracts bed details from a text line like "1 giường đôi lớn và 2 giường nệm futon"
func parseBedLine(line string) []model.BedDetail {
	var beds []model.BedDetail
	lower := strings.ToLower(line)

	// Vietnamese bed patterns — ORDER MATTERS (most specific first)
	bedPatterns := []struct {
		pattern string
		bedType string
	}{
		// "giường đôi cực lớn" = Super King (>180cm) — must be before "giường đôi lớn"
		{`(\d+)\s*giường đôi\s*cực\s*lớn`, "super_king"},
		// "giường đôi lớn" = Queen (150-180cm) — must be before generic "giường đôi"
		{`(\d+)\s*giường đôi\s*lớn`, "queen"},
		// Generic "giường đôi" = Double
		{`(\d+)\s*giường đôi`, "double"},
		{`(\d+)\s*giường đơn`, "single"},
		{`(\d+)\s*giường(?:\s*nệm)?\s*futon`, "futon"},
		{`(\d+)\s*giường tầng`, "bunk"},
		{`(\d+)\s*giường sofa`, "sofa"},
		{`(\d+)\s*giường\s*cực\s*dài`, "extra_long"},
		{`(\d+)\s*giường(?:\s*cỡ)?\s*super\s*king`, "super_king"},
		// English patterns
		{`(\d+)\s*extra[\s-]*large\s*double\s*bed`, "super_king"},
		{`(\d+)\s*(?:large\s+)?double\s*bed`, "queen"},
		{`(\d+)\s*(?:super\s*)?king(?:\s*size)?\s*bed`, "super_king"},
		{`(\d+)\s*queen(?:\s*size)?\s*bed`, "queen"},
		{`(\d+)\s*double\s*bed`, "double"},
		{`(\d+)\s*single\s*bed`, "single"},
		{`(\d+)\s*twin\s*bed`, "single"},
		{`(\d+)\s*bunk\s*bed`, "bunk"},
		{`(\d+)\s*sofa\s*bed`, "sofa"},
		{`(\d+)\s*futon`, "futon"},
	}

	for _, bp := range bedPatterns {
		re := regexp.MustCompile(`(?i)` + bp.pattern)
		for _, match := range re.FindAllStringSubmatch(lower, -1) {
			if qty, err := strconv.Atoi(match[1]); err == nil && qty > 0 {
				// Check if this bed type already exists
				found := false
				for i, b := range beds {
					if b.BedType == bp.bedType {
						beds[i].Quantity += qty
						found = true
						break
					}
				}
				if !found {
					beds = append(beds, model.BedDetail{
						BedType:  bp.bedType,
						Quantity: qty,
					})
				}
			}
		}
	}

	return beds
}

// deduplicateImages removes duplicate images, keeping highest resolution
func deduplicateImages(images []model.Image) []model.Image {
	// Extract base image ID (the numeric part) from booking CDN URLs
	idRe := regexp.MustCompile(`/(\d{6,})\.`)
	bestByID := make(map[string]model.Image)
	orderByID := make(map[string]int)

	for _, img := range images {
		matches := idRe.FindStringSubmatch(img.URL)
		if len(matches) < 2 {
			// Not a standard booking URL, keep as-is
			key := img.URL
			if _, exists := bestByID[key]; !exists {
				bestByID[key] = img
				orderByID[key] = img.Order
			}
			continue
		}
		imgID := matches[1]

		existing, exists := bestByID[imgID]
		if !exists {
			bestByID[imgID] = img
			orderByID[imgID] = img.Order
		} else {
			// Keep the highest resolution (largest max size in URL)
			newRes := extractResolution(img.URL)
			existingRes := extractResolution(existing.URL)
			if newRes > existingRes {
				bestByID[imgID] = img
			}
		}
	}

	// Sort by original order and re-number
	type sortItem struct {
		order int
		img   model.Image
	}
	var items []sortItem
	for id, img := range bestByID {
		items = append(items, sortItem{order: orderByID[id], img: img})
	}
	// Simple sort
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].order < items[i].order {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	var result []model.Image
	for idx, item := range items {
		item.img.Order = idx + 1
		result = append(result, item.img)
	}
	return result
}

// extractResolution gets the max dimension from a Booking CDN URL
func extractResolution(url string) int {
	re := regexp.MustCompile(`/max(\d+)`)
	if m := re.FindStringSubmatch(url); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n
		}
	}
	return 0
}
