package browser

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/playwright-community/playwright-go"
)

// Browser wraps Playwright for headless Chrome operations
type Browser struct {
	pw      *playwright.Playwright
	browser playwright.Browser
	mu      sync.Mutex
}

// New creates a new headless browser instance with stealth settings
func New() (*Browser, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("could not start playwright: %w", err)
	}

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--disable-dev-shm-usage",
			"--no-sandbox",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not launch browser: %w", err)
	}

	return &Browser{pw: pw, browser: browser}, nil
}

// addBookingDates appends checkin/checkout query params to Booking URLs
// so prices render. Uses next weekday (Mon→Tue) as default.
func addBookingDates(rawURL string) string {
	if !strings.Contains(rawURL, "booking.com") {
		return rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	// Only add dates if not already present
	if q.Get("checkin") != "" {
		return rawURL
	}
	// Find next Monday
	now := time.Now()
	daysUntilMon := (8 - int(now.Weekday())) % 7
	if daysUntilMon == 0 {
		daysUntilMon = 7
	}
	checkin := now.AddDate(0, 0, daysUntilMon)
	checkout := checkin.AddDate(0, 0, 1)
	q.Set("checkin", checkin.Format("2006-01-02"))
	q.Set("checkout", checkout.Format("2006-01-02"))
	q.Set("group_adults", "2")
	u.RawQuery = q.Encode()
	return u.String()
}

// FetchPage navigates to a URL and returns the fully rendered HTML
func (b *Browser) FetchPage(rawURL string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	url := addBookingDates(rawURL)

	context, err := b.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"),
		Locale:    playwright.String("vi-VN"),
		ExtraHttpHeaders: map[string]string{
			"Accept-Language": "vi-VN,vi;q=0.9,en-US;q=0.8,en;q=0.7",
		},
	})
	if err != nil {
		return "", fmt.Errorf("could not create context: %w", err)
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return "", fmt.Errorf("could not create page: %w", err)
	}

	// Stealth: remove webdriver flag
	page.AddInitScript(playwright.Script{
		Content: playwright.String(`
			Object.defineProperty(navigator, 'webdriver', { get: () => false });
			window.chrome = { runtime: {} };
			Object.defineProperty(navigator, 'plugins', { get: () => [1, 2, 3, 4, 5] });
			Object.defineProperty(navigator, 'languages', { get: () => ['vi-VN', 'vi', 'en-US', 'en'] });
		`),
	})

	// Navigate
	_, err = page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(30000),
	})
	if err != nil {
		return "", fmt.Errorf("navigate error: %w", err)
	}

	// Wait for content to render
	time.Sleep(3 * time.Second)

	// Scroll to trigger lazy-loaded images
	page.Evaluate(`window.scrollTo(0, document.body.scrollHeight / 2)`)
	time.Sleep(1 * time.Second)
	page.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`)
	time.Sleep(2 * time.Second)

	// Inject extracted price data into DOM for goquery
	injectPriceData(page)

	// Get full HTML
	html, err := page.Content()
	if err != nil {
		return "", fmt.Errorf("get content error: %w", err)
	}

	return html, nil
}

// FetchPageWithImages navigates and captures both HTML and ALL gallery images
func (b *Browser) FetchPageWithImages(rawURL string, imageDir string) (string, []DownloadedImage, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	url := addBookingDates(rawURL)

	context, err := b.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"),
		Locale:    playwright.String("vi-VN"),
		ExtraHttpHeaders: map[string]string{
			"Accept-Language": "vi-VN,vi;q=0.9,en-US;q=0.8,en;q=0.7",
		},
	})
	if err != nil {
		return "", nil, fmt.Errorf("could not create context: %w", err)
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return "", nil, fmt.Errorf("could not create page: %w", err)
	}

	// Stealth
	page.AddInitScript(playwright.Script{
		Content: playwright.String(`
			Object.defineProperty(navigator, 'webdriver', { get: () => false });
			window.chrome = { runtime: {} };
		`),
	})

	// Navigate
	_, err = page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(30000),
	})
	if err != nil {
		return "", nil, fmt.Errorf("navigate error: %w", err)
	}

	time.Sleep(3 * time.Second)

	// Extract ALL image URLs from page's embedded data + DOM
	allImageURLs, _ := page.Evaluate(`() => {
		const urls = new Set();
		// Method 1: All img tags with booking CDN
		document.querySelectorAll('img[src*="bstatic.com"]').forEach(img => {
			urls.add(img.src);
		});
		// Method 2: data-thumb-url attributes
		document.querySelectorAll('[data-thumb-url]').forEach(el => {
			urls.add(el.getAttribute('data-thumb-url'));
		});
		// Method 3: Inline styles with background-image
		document.querySelectorAll('[style*="bstatic.com"]').forEach(el => {
			const m = el.style.backgroundImage.match(/url\("?([^"]+)"?\)/);
			if (m) urls.add(m[1]);
		});
		// Method 4: Script tags containing image data
		document.querySelectorAll('script').forEach(s => {
			const matches = s.textContent.matchAll(/https?:\/\/cf\.bstatic\.com\/xdata\/images\/hotel\/[^"'\s,]+/g);
			for (const m of matches) urls.add(m[0]);
		});
		// Method 5: a tags with href to images
		document.querySelectorAll('a[href*="bstatic.com/xdata/images"]').forEach(a => {
			urls.add(a.href);
		});
		return Array.from(urls).filter(u => u && u.includes('bstatic.com/xdata/images'));
	}`)

	var extractedURLs []string
	if arr, ok := allImageURLs.([]interface{}); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				extractedURLs = append(extractedURLs, s)
			}
		}
	}

	// Open gallery and scroll through ALL images to capture more
	page.Click(`a.bh-photo-grid-item`, playwright.PageClickOptions{
		Timeout: playwright.Float(3000),
	})
	time.Sleep(2 * time.Second)

	// Scroll through entire gallery (up to 80 images)
	for i := 0; i < 80; i++ {
		page.Keyboard().Press("ArrowRight")
		time.Sleep(200 * time.Millisecond)
	}

	// Extract gallery image URLs after scrolling
	galleryURLs, _ := page.Evaluate(`() => {
		const urls = new Set();
		document.querySelectorAll('img[src*="bstatic.com"]').forEach(img => urls.add(img.src));
		document.querySelectorAll('[data-photo-id] img').forEach(img => urls.add(img.src));
		return Array.from(urls).filter(u => u && u.includes('bstatic.com/xdata/images'));
	}`)

	if arr, ok := galleryURLs.([]interface{}); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				extractedURLs = append(extractedURLs, s)
			}
		}
	}

	page.Keyboard().Press("Escape")
	time.Sleep(1 * time.Second)

	// Scroll page for remaining content (amenities, rooms, etc.)
	page.Evaluate(`window.scrollTo(0, document.body.scrollHeight / 2)`)
	time.Sleep(1 * time.Second)
	page.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`)
	time.Sleep(2 * time.Second)

	// Inject extracted price data into DOM for goquery
	injectPriceData(page)

	html, err := page.Content()
	if err != nil {
		return "", nil, fmt.Errorf("get content error: %w", err)
	}

	// Deduplicate and upgrade to max resolution
	uniqueURLs := deduplicateAndUpgrade(extractedURLs)
	fmt.Fprintf(os.Stderr, "🖼  Found %d unique images\n", len(uniqueURLs))

	// Download ALL images via browser fetch (CDN bypass)
	var capturedImages []DownloadedImage
	for _, imgURL := range uniqueURLs {
		result, err := page.Evaluate(fmt.Sprintf(`async () => {
			try {
				const resp = await fetch("%s");
				if (!resp.ok) return null;
				const blob = await resp.blob();
				return new Promise((resolve) => {
					const reader = new FileReader();
					reader.onloadend = () => resolve(reader.result);
					reader.readAsDataURL(blob);
				});
			} catch(e) { return null; }
		}`, imgURL))

		if err == nil && result != nil {
			if dataURL, ok := result.(string); ok && len(dataURL) > 100 {
				data := parseDataURL(dataURL)
				if len(data) > 1000 {
					capturedImages = append(capturedImages, DownloadedImage{
						URL:  imgURL,
						Data: data,
					})
				}
			}
		}
	}

	return html, capturedImages, nil
}

// deduplicateAndUpgrade removes duplicate images and upgrades to max resolution
func deduplicateAndUpgrade(urls []string) []string {
	seen := make(map[string]string) // imgID → best URL
	var order []string

	idRe := regexp.MustCompile(`/(\d{6,})\.(jpe?g|png|webp)`)
	resRe := regexp.MustCompile(`/max\d+x?\d*/`)

	for _, u := range urls {
		m := idRe.FindStringSubmatch(u)
		if len(m) < 2 {
			continue
		}
		imgID := m[1]

		// Upgrade resolution in URL path (keep query params for auth)
		upgraded := resRe.ReplaceAllString(u, "/max1280x900/")

		if _, exists := seen[imgID]; !exists {
			order = append(order, imgID)
		}
		// Keep the longest URL (usually has auth params)
		if existing, exists := seen[imgID]; !exists || len(upgraded) > len(existing) {
			seen[imgID] = upgraded
		}
	}

	var result []string
	for _, id := range order {
		result = append(result, seen[id])
	}
	return result
}

// injectPriceData extracts prices via JS and injects into DOM for goquery
func injectPriceData(page playwright.Page) {
	page.Evaluate(`() => {
		const prices = new Set();
		// Find all text nodes containing VND prices
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		while (walker.nextNode()) {
			const text = walker.currentNode.textContent;
			// Match VND patterns with dot separators: "VND 1.234.567", "450.000 ₫"
			const matches = text.matchAll(/(VND|₫)\s*([\d.]{5,})|(\d{1,3}(?:\.\d{3})+)\s*(VND|₫)/g);
			for (const m of matches) {
				const numStr = (m[2] || m[3] || '').replace(/\./g, '');
				const num = parseInt(numStr);
				// Reasonable nightly rate: 100k - 50M VND
				if (num >= 100000 && num <= 50000000) prices.add(num);
			}
		}
		// Inject as hidden div
		if (prices.size > 0) {
			const div = document.createElement('div');
			div.id = 'stayx-extracted-prices';
			div.style.display = 'none';
			div.setAttribute('data-prices', JSON.stringify([...prices]));
			document.body.appendChild(div);
		}
	}`)
}

// parseDataURL extracts raw bytes from a data URL (data:image/jpeg;base64,...)
func parseDataURL(dataURL string) []byte {
	idx := 0
	for i := range dataURL {
		if dataURL[i] == ',' {
			idx = i + 1
			break
		}
	}
	if idx == 0 || idx >= len(dataURL) {
		return nil
	}

	data, err := base64.StdEncoding.DecodeString(dataURL[idx:])
	if err != nil {
		return nil
	}
	return data
}

// Close closes the browser
func (b *Browser) Close() {
	if b.browser != nil {
		b.browser.Close()
	}
	if b.pw != nil {
		b.pw.Stop()
	}
}

// DownloadedImage holds image data captured from browser
type DownloadedImage struct {
	URL  string
	Data []byte
}

// Helper functions
func isBookingImage(url string) bool {
	return len(url) > 0 &&
		(contains(url, "bstatic.com/xdata/images/hotel") ||
			contains(url, "bstatic.com/xdata/images/property"))
}

func isImageContentType(ct string) bool {
	return contains(ct, "image/jpeg") || contains(ct, "image/png") || contains(ct, "image/webp")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
