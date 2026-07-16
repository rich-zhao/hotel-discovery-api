package hotels

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"slices"
	"time"
)

type JSONStore struct {
	hotels []Hotel
}

func generateDateRange(start, end string) []string {
	s, err := time.Parse("2006-01-02", start)
	if err != nil {
		return nil
	}
	e, err := time.Parse("2006-01-02", end)
	if err != nil {
		return nil
	}
	var dates []string
	for d := s; d.Before(e); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format("2006-01-02"))
	}
	return dates
}

func hasAllDates(available []string, required []string) bool {
	if len(required) == 0 {
		return true
	}
	set := make(map[string]bool, len(available))
	for _, d := range available {
		set[d] = true
	}
	for _, d := range required {
		if !set[d] {
			return false
		}
	}
	return true
}

func NewJSONStore(jsonPath string) (*JSONStore, error) {
	fileBytes, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, err
	}
	var hotels []Hotel
	if err := json.Unmarshal(fileBytes, &hotels); err != nil {
		return nil, err
	}
	return &JSONStore{hotels}, nil
}

func (s *JSONStore) GetAll(_ context.Context, f Filters) []Hotel {
	minPrice := 0.0
	if f.MinPrice != nil {
		minPrice = *f.MinPrice
	}
	maxPrice := math.MaxFloat64
	if f.MaxPrice != nil {
		maxPrice = *f.MaxPrice
	}

	result := []Hotel{}
	for _, hotel := range s.hotels {
		if f.City != nil && hotel.Address.City != *f.City {
			continue
		}
		if len(f.StarRating) > 0 && !slices.Contains(f.StarRating, hotel.StarRating) {
			continue
		}
		if len(f.Amenities) > 0 {
			match := true
			for _, a := range f.Amenities {
				if !slices.Contains(hotel.Amenities, a) {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}
		hasRoom := false
		for _, room := range hotel.Rooms {
			if room.PricePerNight < minPrice || room.PricePerNight > maxPrice {
				continue
			}
			if f.MinDate != "" && f.MaxDate != "" {
				if !hasAllDates(room.AvailableDates, generateDateRange(f.MinDate, f.MaxDate)) {
					continue
				}
			} else if f.MinDate != "" || f.MaxDate != "" {
				dateMatch := false
				for _, d := range room.AvailableDates {
					if (f.MinDate == "" || d >= f.MinDate) && (f.MaxDate == "" || d <= f.MaxDate) {
						dateMatch = true
						break
					}
				}
				if !dateMatch {
					continue
				}
			}
			hasRoom = true
			break
		}
		if !hasRoom {
			continue
		}
		result = append(result, hotel)
	}
	return result
}

func (s *JSONStore) GetByID(_ context.Context, id string) (*Hotel, bool) {
	for i := range s.hotels {
		if s.hotels[i].ID == id {
			return &s.hotels[i], true
		}
	}
	return nil, false
}

func (s *JSONStore) GetRoomAvailability(ctx context.Context, hotelID string, checkIn, checkOut string) ([]Room, bool) {
	hotel, ok := s.GetByID(ctx, hotelID)
	if !ok {
		return nil, false
	}
	available := []Room{}
	for _, room := range hotel.Rooms {
		if checkIn != "" && checkOut != "" {
			if hasAllDates(room.AvailableDates, generateDateRange(checkIn, checkOut)) {
				available = append(available, room)
			}
		} else if checkIn == "" && checkOut == "" {
			available = append(available, room)
		} else {
			// single bound: any date in range qualifies (simplified — not a full booking check)
			for _, d := range room.AvailableDates {
				if (checkIn == "" || d >= checkIn) && (checkOut == "" || d <= checkOut) {
					available = append(available, room)
					break
				}
			}
		}
	}
	return available, true
}
