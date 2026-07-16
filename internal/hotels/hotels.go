package hotels

import "context"

type Hotel struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	StarRating    int      `json:"star_rating"`
	OverallRating float64  `json:"overall_rating"`
	ReviewCount   int      `json:"review_count"`
	Address       Address  `json:"address"`
	Contact       Contact  `json:"contact"`
	Amenities     []string `json:"amenities"`
	Policies      Policies `json:"policies"`
	Rooms         []Room   `json:"rooms"`
}

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	ZipCode string `json:"zip_code"`
	Country string `json:"country"`
}

type Contact struct {
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type Policies struct {
	CheckInTime  string `json:"check_in_time"`
	CheckOutTime string `json:"check_out_time"`
	Cancellation string `json:"cancellation"`
}

type Room struct {
	RoomID         string   `json:"room_id"`
	RoomType       string   `json:"type"`
	BedType        string   `json:"bed_type"`
	BedCount       int      `json:"bed_count"`
	MaxOccupancy   int      `json:"max_occupancy"`
	SquareFeet     int      `json:"square_footage"`
	PricePerNight  float64  `json:"price_per_night"`
	RoomAmenities  []string `json:"room_amenities"`
	AvailableDates []string `json:"available_dates"`
}

type Filters struct {
	City       *string
	StarRating []int
	MinPrice   *float64
	MaxPrice   *float64
	Amenities  []string
	MinDate    string
	MaxDate    string
}

type HotelService interface {
	GetAll(ctx context.Context, f Filters) []Hotel
	GetByID(ctx context.Context, id string) (*Hotel, bool)
	GetRoomAvailability(ctx context.Context, hotelID string, checkIn, checkOut string) ([]Room, bool)
}
