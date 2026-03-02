package model

// Listing represents the StayX listing structure
type Listing struct {
	Title       string  `json:"title"`
	Type        string  `json:"type"` // villa, suite, apartment, house, studio, penthouse, room
	Capacity    int     `json:"capacity"`
	Bedrooms    int     `json:"bedrooms"`
	Bathrooms   int     `json:"bathrooms"`
	Toilets     int     `json:"toilets"`
	Beds        int     `json:"beds"`
	AreaSqm     float64 `json:"area_sqm,omitempty"`
	Address     string  `json:"address"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	Description string  `json:"description"`
	Content     string  `json:"content,omitempty"`

	// Pricing
	PublicPrice        float64 `json:"public_price,omitempty"`         // Booking weekday price per night
	WeekendRatePercent float64 `json:"weekend_rate_percent,omitempty"` // Weekend surcharge % (e.g. 20 = +20%)

	// Policies
	CheckInFrom     string `json:"check_in_from,omitempty"`
	CheckInTo       string `json:"check_in_to,omitempty"`
	CheckOutFrom    string `json:"check_out_from,omitempty"`
	CheckOutTo      string `json:"check_out_to,omitempty"`
	PetsAllowed     *bool  `json:"pets_allowed,omitempty"`
	SmokingAllowed  *bool  `json:"smoking_allowed,omitempty"`
	ChildrenAllowed *bool  `json:"children_allowed,omitempty"`
	PartiesAllowed  *bool  `json:"parties_allowed,omitempty"`
	ParkingType     string `json:"parking_type,omitempty"` // free, paid, none

	// Amenities (StayX IDs)
	AmenityIDs []int `json:"amenity_ids"`

	// Bedroom details
	BedroomDetails []BedroomDetail `json:"bedroom_details,omitempty"`
}

// BedroomDetail represents a bedroom with its beds (maps to listing_bedrooms + listing_beds)
type BedroomDetail struct {
	Name  string      `json:"name"`  // e.g. "Phòng ngủ 1"
	Order int         `json:"order"` // display order
	Beds  []BedDetail `json:"beds"`
}

// BedDetail represents a bed in a bedroom (maps to listing_beds)
type BedDetail struct {
	BedType         string `json:"bed_type"`                   // single, double, king, super_king, bunk, sofa, futon
	Quantity        int    `json:"quantity"`                   // number of beds
	SizeDescription string `json:"size_description,omitempty"` // e.g. "150cm x 200cm"
}

// Image represents a scraped image
type Image struct {
	URL       string `json:"url"`
	LocalPath string `json:"local_path,omitempty"` // filled after download
	Order     int    `json:"order"`
}

// ScrapeResult is the full output of a scrape
type ScrapeResult struct {
	Source    string  `json:"source"`
	SourceURL string  `json:"source_url"`
	ScrapedAt string  `json:"scraped_at"`
	Listing   Listing `json:"listing"`
	Images    []Image `json:"images"`
}
