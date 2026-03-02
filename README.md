# StayX OTA Scraper

CLI tool viết bằng Go để scrape listing từ Booking.com, Airbnb, Agoda → JSON tương thích StayX API.

## Cài đặt

```bash
cd tools/stayx-scraper
go mod tidy
go build -o stayx-scraper ./cmd/scraper
```

## Sử dụng

```bash
# Scrape listing từ Booking.com
./stayx-scraper scrape "https://www.booking.com/hotel/vn/your-hotel.html"

# Lưu ra file JSON
./stayx-scraper scrape "https://www.booking.com/hotel/vn/your-hotel.html" -o listing.json

# Scrape + download ảnh
./stayx-scraper scrape "https://www.booking.com/hotel/vn/your-hotel.html" -o listing.json -d ./images/
```

## Output

JSON format tương thích StayX API. Xem `listing_scrape_mapping.md` để biết chi tiết các field.

## Platforms hỗ trợ

- ✅ Booking.com
- 🔲 Airbnb (planned)
- 🔲 Agoda (planned)
