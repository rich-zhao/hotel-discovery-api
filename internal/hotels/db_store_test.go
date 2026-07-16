package hotels

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// dbStore is set up once in TestMain and reused across all DB tests.
var dbStore *DBStore

// TestMain creates a _test database, migrates, seeds testHotels, then runs all tests.
// DB tests skip individually when dbStore is nil (DATABASE_URL not set).
func TestMain(m *testing.M) {
	if connStr := os.Getenv("DATABASE_URL"); connStr != "" {
		testConnStr, err := testDBConnStr(connStr)
		if err == nil {
			err = ensureTestDatabase(connStr, testConnStr)
		}
		if err == nil {
			var store *DBStore
			store, err = NewDBStore(testConnStr)
			if err == nil {
				err = seedDBFixtures(store.db)
				if err == nil {
					dbStore = store
				}
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "db_store_test setup: %v\n", err)
		}
	}
	os.Exit(m.Run())
}

// testDBConnStr appends "_test" to the database name in the connection string.
func testDBConnStr(connStr string) (string, error) {
	u, err := url.Parse(connStr)
	if err != nil {
		return "", err
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	parts[0] = parts[0] + "_test"
	u.Path = "/" + strings.Join(parts, "/")
	return u.String(), nil
}

// ensureTestDatabase creates the test database if it does not exist.
func ensureTestDatabase(baseConnStr, testConnStr string) error {
	u, _ := url.Parse(testConnStr)
	dbName := strings.TrimPrefix(u.Path, "/")

	u2, _ := url.Parse(baseConnStr)
	u2.Path = "/postgres"
	conn, err := pgx.Connect(context.Background(), u2.String())
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer conn.Close(context.Background())

	var exists bool
	_ = conn.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)`, dbName,
	).Scan(&exists)
	if !exists {
		_, err = conn.Exec(context.Background(), `CREATE DATABASE `+dbName)
		if err != nil {
			return fmt.Errorf("create test db: %w", err)
		}
	}
	return nil
}

// seedDBFixtures truncates tables and inserts testHotels into the test database.
func seedDBFixtures(db *pgxpool.Pool) error {
	ctx := context.Background()
	if _, err := db.Exec(ctx, `TRUNCATE rooms, hotels RESTART IDENTITY CASCADE`); err != nil {
		return fmt.Errorf("truncate: %w", err)
	}
	for _, h := range testHotels {
		addrJSON, _ := json.Marshal(h.Address)
		contactJSON, _ := json.Marshal(h.Contact)
		policiesJSON, _ := json.Marshal(h.Policies)
		amenities := h.Amenities
		if amenities == nil {
			amenities = []string{}
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO hotels (id, name, description, star_rating, overall_rating, review_count, address, contact, amenities, policies)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			h.ID, h.Name, h.Description, h.StarRating, h.OverallRating, h.ReviewCount,
			addrJSON, contactJSON, amenities, policiesJSON,
		); err != nil {
			return fmt.Errorf("insert hotel %s: %w", h.ID, err)
		}
		for _, r := range h.Rooms {
			roomAmenities := r.RoomAmenities
			if roomAmenities == nil {
				roomAmenities = []string{}
			}
			availDates := r.AvailableDates
			if availDates == nil {
				availDates = []string{}
			}
			if _, err := db.Exec(ctx, `
				INSERT INTO rooms (room_id, hotel_id, type, bed_type, bed_count, max_occupancy, square_footage, price_per_night, room_amenities, available_dates)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
				r.RoomID, h.ID, r.RoomType, r.BedType, r.BedCount, r.MaxOccupancy,
				r.SquareFeet, r.PricePerNight, roomAmenities, availDates,
			); err != nil {
				return fmt.Errorf("insert room %s: %w", r.RoomID, err)
			}
		}
	}
	return nil
}

func TestDBGetAll(t *testing.T) {
	if dbStore == nil {
		t.Skip("DATABASE_URL not set; skipping DB integration tests")
	}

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
			wantCount: 0,
		},
		{
			name:      "star rating 5",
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
			name:      "max price 150",
			filters:   Filters{MaxPrice: ptr(150.0)},
			wantIDs:   []string{"hotel-03", "hotel-04"},
			wantCount: 2,
		},
		{
			name:      "min price 200",
			filters:   Filters{MinPrice: ptr(200.0)},
			wantIDs:   []string{"hotel-01", "hotel-03"},
			wantCount: 2,
		},
		{
			name:      "price range 150-200",
			filters:   Filters{MinPrice: ptr(150.0), MaxPrice: ptr(200.0)},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			name:      "amenities pool",
			filters:   Filters{Amenities: []string{"pool"}},
			wantIDs:   []string{"hotel-01", "hotel-02", "hotel-04"},
			wantCount: 3,
		},
		{
			name:      "amenities pool and spa — only hotel-01 has both",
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
			// single bound — partial match: any date >= 07-13
			name:      "min date only — partial match",
			filters:   Filters{MinDate: "2026-07-13"},
			wantIDs:   []string{"hotel-03"},
			wantCount: 1,
		},
		{
			// single bound — partial match: any date <= 07-11
			name:      "max date only — partial match",
			filters:   Filters{MaxDate: "2026-07-11"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// both bounds — full match: all nights required
			// generateDateRange(07-10,07-11) = [07-10] — one night
			// hotel-01: room-01a [10,11,12] ✓, room-01b [10,11] ✓ → included
			// hotel-02: room-02a [10,11,12] ✓ → included
			// hotel-03: room-03a [12,13] missing 07-10 → no qualifying room → excluded
			// hotel-04: empty dates → excluded
			name:      "full-match one night 07-10 to 07-11",
			filters:   Filters{MinDate: "2026-07-10", MaxDate: "2026-07-11"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// generateDateRange(07-10,07-13) = [07-10,07-11,07-12] — three nights
			// hotel-01: room-01a [10,11,12] has all ✓ → included
			// hotel-02: room-02a [10,11,12] has all ✓ → included
			// hotel-03: room-03a [12,13] missing 07-10,07-11 → excluded; room-03b [13,14] missing all → excluded
			// hotel-04: empty → excluded
			name:      "full-match three nights excludes partial hotels",
			filters:   Filters{MinDate: "2026-07-10", MaxDate: "2026-07-13"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// generateDateRange(07-12,07-14) = [07-12,07-13]
			// hotel-03: room-03a [12,13] has both ✓ → included
			// hotel-01: room-01a [10,11,12] missing 07-13 → excluded
			name:      "full-match selects hotel with all nights available",
			filters:   Filters{MinDate: "2026-07-12", MaxDate: "2026-07-14"},
			wantIDs:   []string{"hotel-03"},
			wantCount: 1,
		},
		{
			name:      "full-match no overlap",
			filters:   Filters{MinDate: "2026-07-20", MaxDate: "2026-07-25"},
			wantCount: 0,
		},
		{
			name:      "combined city and star rating",
			filters:   Filters{City: ptr("Chicago"), StarRating: []int{4}},
			wantIDs:   []string{"hotel-02"},
			wantCount: 1,
		},
		{
			name:      "combined city and max price",
			filters:   Filters{City: ptr("Chicago"), MaxPrice: ptr(200.0)},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
		{
			// min_date only — partial: any date >= 07-10; hotel-04 has no dates → excluded
			name:      "combined city and single date bound",
			filters:   Filters{City: ptr("Chicago"), MinDate: "2026-07-10"},
			wantIDs:   []string{"hotel-01", "hotel-02"},
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dbStore.GetAll(context.Background(), tt.filters)
			if len(got) != tt.wantCount {
				t.Errorf("got %d hotels, want %d", len(got), tt.wantCount)
			}
			gotIDs := make(map[string]bool)
			for _, h := range got {
				gotIDs[h.ID] = true
			}
			for _, id := range tt.wantIDs {
				if !gotIDs[id] {
					t.Errorf("expected hotel %s in results", id)
				}
			}
		})
	}
}

func TestDBGetByID(t *testing.T) {
	if dbStore == nil {
		t.Skip("DATABASE_URL not set; skipping DB integration tests")
	}

	tests := []struct {
		name      string
		id        string
		wantFound bool
		wantName  string
		wantRooms int
		wantCity  string
	}{
		{
			name:      "hotel-01 found with rooms",
			id:        "hotel-01",
			wantFound: true,
			wantName:  "Grand Luminary",
			wantRooms: 2,
			wantCity:  "Chicago",
		},
		{
			name:      "hotel-02 found",
			id:        "hotel-02",
			wantFound: true,
			wantName:  "Riverfront Inn",
			wantRooms: 1,
			wantCity:  "Chicago",
		},
		{
			name:      "hotel-04 found with empty-dates room",
			id:        "hotel-04",
			wantFound: true,
			wantName:  "Neon Palms",
			wantRooms: 1,
			wantCity:  "Miami",
		},
		{
			name:      "not found",
			id:        "hotel-99",
			wantFound: false,
		},
		{
			name:      "empty id not found",
			id:        "",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := dbStore.GetByID(context.Background(), tt.id)
			if ok != tt.wantFound {
				t.Fatalf("found=%v, want %v", ok, tt.wantFound)
			}
			if !tt.wantFound {
				return
			}
			if got.Name != tt.wantName {
				t.Errorf("name=%q, want %q", got.Name, tt.wantName)
			}
			if got.Address.City != tt.wantCity {
				t.Errorf("city=%q, want %q", got.Address.City, tt.wantCity)
			}
			if len(got.Rooms) != tt.wantRooms {
				t.Errorf("rooms=%d, want %d", len(got.Rooms), tt.wantRooms)
			}
		})
	}
}

func TestDBGetRoomAvailability(t *testing.T) {
	if dbStore == nil {
		t.Skip("DATABASE_URL not set; skipping DB integration tests")
	}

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
			name:      "no date filter returns all rooms",
			hotelID:   "hotel-01",
			checkIn:   "",
			checkOut:  "",
			wantOK:    true,
			wantRooms: []string{"room-01a", "room-01b"},
		},
		{
			name:    "no date filter hotel-04 returns empty-dates room",
			hotelID: "hotel-04",
			checkIn: "",
			checkOut: "",
			wantOK:    true,
			wantRooms: []string{"room-04a"},
		},
		{
			// generateDateRange(07-10,07-12) = [07-10,07-11]
			// room-01a [10,11,12] has both ✓; room-01b [10,11] has both ✓
			name:      "full-match both rooms cover checkout-2 nights",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-12",
			wantOK:    true,
			wantRooms: []string{"room-01a", "room-01b"},
		},
		{
			// generateDateRange(07-10,07-13) = [07-10,07-11,07-12]
			// room-01a [10,11,12] ✓; room-01b [10,11] missing 07-12 → excluded
			name:      "full-match excludes room missing one night",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-13",
			wantOK:    true,
			wantRooms: []string{"room-01a"},
		},
		{
			// hotel-03: room-03a [12,13] ✓ for 07-12 to 07-13 (one night)
			// room-03b [13,14] missing 07-12 → excluded
			name:      "full-match one room qualifies",
			hotelID:   "hotel-03",
			checkIn:   "2026-07-12",
			checkOut:  "2026-07-13",
			wantOK:    true,
			wantRooms: []string{"room-03a"},
		},
		{
			// generateDateRange(07-13,07-15) = [07-13,07-14]
			// room-03a [12,13] missing 07-14 → excluded
			// room-03b [13,14] has both ✓ → included
			name:      "full-match only room-03b covers two nights",
			hotelID:   "hotel-03",
			checkIn:   "2026-07-13",
			checkOut:  "2026-07-15",
			wantOK:    true,
			wantRooms: []string{"room-03b"},
		},
		{
			// hotel-04 has room-04a with empty dates — date filter excludes it
			name:      "hotel with empty-dates room excluded by date filter",
			hotelID:   "hotel-04",
			checkIn:   "2026-07-10",
			checkOut:  "2026-07-12",
			wantOK:    true,
			wantRooms: []string{},
		},
		{
			// single bound check_in only — partial match
			name:      "single bound check_in only — partial match",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-12",
			checkOut:  "",
			wantOK:    true,
			wantRooms: []string{"room-01a"},
		},
		{
			name:      "no rooms in range",
			hotelID:   "hotel-01",
			checkIn:   "2026-07-20",
			checkOut:  "2026-07-25",
			wantOK:    true,
			wantRooms: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := dbStore.GetRoomAvailability(context.Background(), tt.hotelID, tt.checkIn, tt.checkOut)
			if ok != tt.wantOK {
				t.Fatalf("ok=%v, want %v", ok, tt.wantOK)
			}
			if tt.wantRooms == nil {
				return
			}
			if len(got) != len(tt.wantRooms) {
				t.Errorf("got %d rooms, want %d: %v", len(got), len(tt.wantRooms), roomIDs(got))
				return
			}
			gotIDs := make(map[string]bool)
			for _, r := range got {
				gotIDs[r.RoomID] = true
			}
			for _, id := range tt.wantRooms {
				if !gotIDs[id] {
					t.Errorf("expected room %s in results", id)
				}
			}
		})
	}
}

func roomIDs(rooms []Room) []string {
	ids := make([]string, len(rooms))
	for i, r := range rooms {
		ids[i] = r.RoomID
	}
	return ids
}
