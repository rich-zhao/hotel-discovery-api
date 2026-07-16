package hotels

import (
	"context"
	"testing"
)

func ptr[T any](v T) *T { return &v }

var testHotels = []Hotel{
	{
		ID: "hotel-01", Name: "Grand Luminary",
		StarRating: 5, OverallRating: 4.8,
		Address:   Address{City: "Chicago", State: "IL"},
		Amenities: []string{"pool", "spa", "free Wi-Fi"},
		Rooms: []Room{
			{RoomID: "room-01a", PricePerNight: 299, AvailableDates: []string{"2026-07-10", "2026-07-11", "2026-07-12"}},
			{RoomID: "room-01b", PricePerNight: 199, AvailableDates: []string{"2026-07-10", "2026-07-11"}},
		},
	},
	{
		ID: "hotel-02", Name: "Riverfront Inn",
		StarRating: 4, OverallRating: 4.3,
		Address:   Address{City: "Chicago", State: "IL"},
		Amenities: []string{"pool", "free Wi-Fi", "restaurant"},
		Rooms: []Room{
			{RoomID: "room-02a", PricePerNight: 175, AvailableDates: []string{"2026-07-10", "2026-07-11", "2026-07-12"}},
		},
	},
	{
		ID: "hotel-03", Name: "Urban Nest",
		StarRating: 4, OverallRating: 4.5,
		Address:   Address{City: "Austin", State: "TX"},
		Amenities: []string{"free Wi-Fi", "fitness_center", "pet_friendly"},
		Rooms: []Room{
			{RoomID: "room-03a", PricePerNight: 145, AvailableDates: []string{"2026-07-12", "2026-07-13"}},
			{RoomID: "room-03b", PricePerNight: 210, AvailableDates: []string{"2026-07-13", "2026-07-14"}},
		},
	},
	{
		ID: "hotel-04", Name: "Neon Palms",
		StarRating: 2, OverallRating: 4.0,
		Address:   Address{City: "Miami", State: "FL"},
		Amenities: []string{"pool", "free Wi-Fi"},
		Rooms: []Room{
			{RoomID: "room-04a", PricePerNight: 95, AvailableDates: []string{}},
		},
	},
}

func newTestStore() *JSONStore {
	hotels := make([]Hotel, len(testHotels))
	copy(hotels, testHotels)
	return &JSONStore{hotels: hotels}
}

func TestGetAll(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()

	tests := []struct {
		name      string
		filters   Filters
		wantIDs   []string
		wantCount int
	}{
		{
			name:      "no filters returns all hotels",
			filters:   Filters{},
			wantIDs:   []string{"hotel-01", "hotel-02", "hotel-03", "hotel-04"},
			wantCount: 4,
		},
		{
			name:      "city filter Chicago",
			filters:   Filters{City: ptr("Chicago")},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			name:      "city filter Austin",
			filters:   Filters{City: ptr("Austin")},
			wantIDs:   []string{"hotel-03"},
			wantCount: 1,
		},
		{
			name:      "city no match",
			filters:   Filters{City: ptr("Seattle")},
			wantIDs:   []string{},
			wantCount: 0,
		},
		{
			name:      "star rating single",
			filters:   Filters{StarRating: []int{5}},
			wantIDs:   []string{"hotel-01"},
			wantCount: 1,
		},
		{
			name:      "star rating multiple",
			filters:   Filters{StarRating: []int{4, 5}},
			wantIDs:   []string{"hotel-01", "hotel-02", "hotel-03"},
			wantCount: 3,
		},
		{
			name:      "star rating no match",
			filters:   Filters{StarRating: []int{3}},
			wantCount: 0,
		},
		{
			name:      "max price filters out expensive rooms",
			filters:   Filters{MaxPrice: ptr(150.0)},
			wantIDs:   []string{"hotel-03", "hotel-04"},
			wantCount: 2,
		},
		{
			name:      "min price filters out cheap rooms",
			filters:   Filters{MinPrice: ptr(200.0)},
			wantIDs:   []string{"hotel-01", "hotel-03"},
			wantCount: 2,
		},
		{
			name:      "price range",
			filters:   Filters{MinPrice: ptr(150.0), MaxPrice: ptr(200.0)},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			name:      "amenities single match",
			filters:   Filters{Amenities: []string{"pool"}},
			wantIDs:   []string{"hotel-01", "hotel-02", "hotel-04"},
			wantCount: 3,
		},
		{
			name:      "amenities all must match",
			filters:   Filters{Amenities: []string{"pool", "spa"}},
			wantIDs:   []string{"hotel-01"},
			wantCount: 1,
		},
		{
			name:      "amenity no match",
			filters:   Filters{Amenities: []string{"marina"}},
			wantCount: 0,
		},
		{
			name:      "min date filters hotels with dates on or after",
			filters:   Filters{MinDate: "2026-07-13"},
			wantIDs:   []string{"hotel-03"},
			wantCount: 1,
		},
		{
			name:      "max date filters hotels with dates on or before",
			filters:   Filters{MaxDate: "2026-07-11"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// generateDateRange("07-10","07-11") = ["07-10"] — both hotels have Jul 10
			name:      "date range both dates full-match one night",
			filters:   Filters{MinDate: "2026-07-10", MaxDate: "2026-07-11"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// generateDateRange("07-10","07-13") = ["07-10","07-11","07-12"]
			// hotel-01: room-01a has all 3 → qualifies; hotel-02: room-02a has all 3 → qualifies
			// hotel-03: room-03a [07-12,07-13] missing 07-10,07-11; room-03b [07-13,07-14] missing all → excluded
			// hotel-04: empty dates → excluded
			name:      "date range full-match three nights excludes partial hotels",
			filters:   Filters{MinDate: "2026-07-10", MaxDate: "2026-07-13"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// generateDateRange("07-12","07-14") = ["07-12","07-13"]
			// hotel-03: room-03a [07-12,07-13] has both → qualifies; hotel-01/02 don't have 07-13
			name:      "date range full-match selects hotel with all required nights",
			filters:   Filters{MinDate: "2026-07-12", MaxDate: "2026-07-14"},
			wantIDs:   []string{"hotel-03"},
			wantCount: 1,
		},
		{
			name:      "date range no overlap",
			filters:   Filters{MinDate: "2026-07-20", MaxDate: "2026-07-25"},
			wantCount: 0,
		},
		{
			name:      "combined city + star rating",
			filters:   Filters{City: ptr("Chicago"), StarRating: []int{4}},
			wantIDs:   []string{"hotel-02"},
			wantCount: 1,
		},
		{
			name:      "combined city + price + date",
			filters:   Filters{City: ptr("Chicago"), MaxPrice: ptr(200.0), MinDate: "2026-07-10"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := store.GetAll(ctx, tt.filters)
			if len(got) != tt.wantCount {
				t.Errorf("got %d hotels, want %d", len(got), tt.wantCount)
			}
			for _, wantID := range tt.wantIDs {
				found := false
				for _, h := range got {
					if h.ID == wantID {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected hotel %s in results", wantID)
				}
			}
		})
	}
}

func TestGetByID(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()

	tests := []struct {
		name      string
		id        string
		wantFound bool
		wantName  string
	}{
		{
			name:      "found",
			id:        "hotel-01",
			wantFound: true,
			wantName:  "Grand Luminary",
		},
		{
			name:      "found second hotel",
			id:        "hotel-03",
			wantFound: true,
			wantName:  "Urban Nest",
		},
		{
			name:      "not found",
			id:        "hotel-99",
			wantFound: false,
		},
		{
			name:      "empty id",
			id:        "",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := store.GetByID(ctx, tt.id)
			if ok != tt.wantFound {
				t.Errorf("GetByID(%q) found=%v, want %v", tt.id, ok, tt.wantFound)
			}
			if tt.wantFound && got.Name != tt.wantName {
				t.Errorf("got name %q, want %q", got.Name, tt.wantName)
			}
			// pointer must not be loop-var address (modifying it should not affect store)
			if ok && got != nil {
				original := got.Name
				got.Name = "MUTATED"
				stored, _ := store.GetByID(ctx, tt.id)
				if stored.Name != "MUTATED" {
					t.Errorf("GetByID returned copy not pointer to store — mutation not reflected")
				}
				got.Name = original // restore
				stored.Name = original
			}
		})
	}
}

func TestGetRoomAvailability(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()

	tests := []struct {
		name      string
		hotelID   string
		checkIn   string
		checkOut  string
		wantOK    bool
		wantRooms []string
	}{
		{
			name:      "hotel not found",
			hotelID:   "hotel-99",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-12",
			wantOK:    false,
			wantRooms: nil,
		},
		{
			name:      "all rooms no date filter",
			hotelID:   "hotel-01",
			checkIn:   "",
			checkOut:  "",
			wantOK:    true,
			wantRooms: []string{"room-01a", "room-01b"},
		},
		{
			// generateDateRange(07-10, 07-12) = [07-10, 07-11]
			// room-01a [10,11,12] has both → included; room-01b [10,11] has both → included
			name:      "full-match both rooms have all required nights",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-12",
			wantOK:    true,
			wantRooms: []string{"room-01a", "room-01b"},
		},
		{
			// generateDateRange(07-10, 07-13) = [07-10, 07-11, 07-12]
			// room-01a [10,11,12] has all 3 → included; room-01b [10,11] missing 07-12 → excluded
			name:      "full-match excludes room missing one night",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-13",
			wantOK:    true,
			wantRooms: []string{"room-01a"},
		},
		{
			name:      "no filter returns all rooms including empty-dates room",
			hotelID:   "hotel-04",
			checkIn:   "",
			checkOut:  "",
			wantOK:    true,
			wantRooms: []string{"room-04a"},
		},
		{
			name:      "only rooms with dates after min (single bound — partial match)",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-12",
			checkOut:  "",
			wantOK:    true,
			wantRooms: []string{"room-01a"},
		},
		{
			name:      "no rooms in date range",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-20",
			checkOut:  "2026-07-25",
			wantOK:    true,
			wantRooms: []string{},
		},
		{
			name:      "hotel with no available dates excluded by date filter",
			hotelID:   "hotel-04",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-12",
			wantOK:    true,
			wantRooms: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := store.GetRoomAvailability(ctx, tt.hotelID, tt.checkIn, tt.checkOut)
			if ok != tt.wantOK {
				t.Errorf("ok=%v, want %v", ok, tt.wantOK)
			}
			if tt.wantRooms != nil && len(got) != len(tt.wantRooms) {
				t.Errorf("got %d rooms, want %d", len(got), len(tt.wantRooms))
				return
			}
			for _, wantID := range tt.wantRooms {
				found := false
				for _, r := range got {
					if r.RoomID == wantID {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected room %s in results", wantID)
				}
			}
		})
	}
}

func TestNewJSONStore(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "file not found",
			path:    "/nonexistent/path.json",
			wantErr: true,
		},
		{
			name:    "valid file",
			path:    "../../data/hotels.json",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, err := NewJSONStore(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewJSONStore() error=%v, wantErr=%v", err, tt.wantErr)
			}
			if !tt.wantErr && store == nil {
				t.Error("expected non-nil store")
			}
		})
	}
}
