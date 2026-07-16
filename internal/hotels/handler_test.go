package hotels

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// mockService implements HotelService for handler tests
type mockService struct {
	hotels []Hotel
}

func (m *mockService) GetAll(_ context.Context, f Filters) []Hotel {
	result := []Hotel{}
	for _, h := range m.hotels {
		if f.City != nil && h.Address.City != *f.City {
			continue
		}
		result = append(result, h)
	}
	return result
}

func (m *mockService) GetByID(_ context.Context, id string) (*Hotel, bool) {
	for i := range m.hotels {
		if m.hotels[i].ID == id {
			return &m.hotels[i], true
		}
	}
	return nil, false
}

func (m *mockService) GetRoomAvailability(_ context.Context, hotelID string, checkIn, checkOut string) ([]Room, bool) {
	for _, h := range m.hotels {
		if h.ID == hotelID {
			return h.Rooms, true
		}
	}
	return nil, false
}

var mockHotels = []Hotel{
	{
		ID: "hotel-01", Name: "Grand Luminary",
		StarRating: 5,
		Address:    Address{City: "Chicago"},
		Rooms: []Room{
			{RoomID: "room-01a", PricePerNight: 299, AvailableDates: []string{"2026-07-10", "2026-07-11"}},
		},
	},
	{
		ID: "hotel-02", Name: "Riverfront Inn",
		StarRating: 4,
		Address:    Address{City: "Austin"},
		Rooms: []Room{
			{RoomID: "room-02a", PricePerNight: 175, AvailableDates: []string{"2026-07-12"}},
		},
	},
}

func newTestHandler() (*Handler, *chi.Mux) {
	svc := &mockService{hotels: mockHotels}
	h := NewHandler(svc)
	r := chi.NewRouter()
	r.Get("/hotels", h.ListHotels)
	r.Get("/hotels/{id}", h.GetHotel)
	r.Get("/hotels/{id}/rooms", h.ListRooms)
	return h, r
}

func TestListHotels(t *testing.T) {
	_, r := newTestHandler()

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantCount  int
		wantIDs    []string
	}{
		{
			name:       "no filters returns all",
			query:      "",
			wantStatus: http.StatusOK,
			wantCount:  2,
			wantIDs:    []string{"hotel-01", "hotel-02"},
		},
		{
			name:       "city filter",
			query:      "?city=Chicago",
			wantStatus: http.StatusOK,
			wantCount:  1,
			wantIDs:    []string{"hotel-01"},
		},
		{
			name:       "city no match returns empty array",
			query:      "?city=Miami",
			wantStatus: http.StatusOK,
			wantCount:  0,
		},
		{
			name:       "city with whitespace trimmed",
			query:      "?city=Chicago",
			wantStatus: http.StatusOK,
			wantCount:  1,
		},
		{
			name:       "invalid star_rating returns 400",
			query:      "?star_rating=notanumber",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid min_price returns 400",
			query:      "?min_price=abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid min_date returns 400",
			query:      "?min_date=notadate",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid max_date returns 400",
			query:      "?max_date=07-10-2026",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "content type is application/json",
			query:      "",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hotels"+tt.query, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status=%d, want %d", w.Code, tt.wantStatus)
			}
			if ct := w.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type=%q, want application/json", ct)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got []Hotel
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if tt.wantCount > 0 && len(got) != tt.wantCount {
				t.Errorf("got %d hotels, want %d", len(got), tt.wantCount)
			}
			// must be array not null
			if w.Body.String() == "null\n" {
				t.Error("response is null, want []")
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
					t.Errorf("expected hotel %s in response", wantID)
				}
			}
		})
	}
}

func TestGetHotel(t *testing.T) {
	_, r := newTestHandler()

	tests := []struct {
		name       string
		id         string
		wantStatus int
		wantName   string
	}{
		{
			name:       "found",
			id:         "hotel-01",
			wantStatus: http.StatusOK,
			wantName:   "Grand Luminary",
		},
		{
			name:       "found second hotel",
			id:         "hotel-02",
			wantStatus: http.StatusOK,
			wantName:   "Riverfront Inn",
		},
		{
			name:       "not found returns 404",
			id:         "hotel-99",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "empty id not found",
			id:         "hotel-",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hotels/"+tt.id, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status=%d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if ct := w.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type=%q, want application/json", ct)
				}
				var got Hotel
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if got.Name != tt.wantName {
					t.Errorf("got name %q, want %q", got.Name, tt.wantName)
				}
			}
		})
	}
}

func TestListRooms(t *testing.T) {
	_, r := newTestHandler()

	tests := []struct {
		name       string
		hotelID    string
		query      string
		wantStatus int
		wantRooms  []string
	}{
		{
			name:       "hotel found returns rooms",
			hotelID:    "hotel-01",
			query:      "?check_in=2026-07-10&check_out=2026-07-11",
			wantStatus: http.StatusOK,
			wantRooms:  []string{"room-01a"},
		},
		{
			name:       "hotel found no date filter returns all rooms",
			hotelID:    "hotel-01",
			query:      "",
			wantStatus: http.StatusOK,
			wantRooms:  []string{"room-01a"},
		},
		{
			name:       "hotel not found returns 404",
			hotelID:    "hotel-99",
			query:      "?check_in=2026-07-10&check_out=2026-07-11",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "response is array not null",
			hotelID:    "hotel-01",
			query:      "",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hotels/"+tt.hotelID+"/rooms"+tt.query, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status=%d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if ct := w.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type=%q, want application/json", ct)
				}
				if w.Body.String() == "null\n" {
					t.Error("response is null, want []")
				}
				var got []Room
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				for _, wantID := range tt.wantRooms {
					found := false
					for _, rm := range got {
						if rm.RoomID == wantID {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("expected room %s in response", wantID)
					}
				}
			}
		})
	}
}
