package hotels

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service HotelService
}

func NewHandler(service HotelService) *Handler {
	return &Handler{service: service}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("json marshal error: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// GET /hotels?city=&star_rating=3,4&min_price=&max_price=&amenities=pool,spa&min_date=2026-07-10&max_date=2026-07-12
func (h *Handler) ListHotels(w http.ResponseWriter, r *http.Request) {
	filters := Filters{}

	if city := strings.TrimSpace(r.URL.Query().Get("city")); city != "" {
		filters.City = &city
	}
	if raw := r.URL.Query().Get("star_rating"); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			if rating, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				filters.StarRating = append(filters.StarRating, rating)
			}
		}
		if len(filters.StarRating) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid star_rating: expected comma-separated integers"})
			return
		}
	}
	if raw := r.URL.Query().Get("min_price"); raw != "" {
		price, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid min_price: expected number"})
			return
		}
		filters.MinPrice = &price
	}
	if raw := r.URL.Query().Get("max_price"); raw != "" {
		price, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid max_price: expected number"})
			return
		}
		filters.MaxPrice = &price
	}
	if amenities := r.URL.Query().Get("amenities"); amenities != "" {
		for _, a := range strings.Split(amenities, ",") {
			if a = strings.TrimSpace(a); a != "" {
				filters.Amenities = append(filters.Amenities, a)
			}
		}
	}
	if raw := r.URL.Query().Get("min_date"); raw != "" {
		if !validDate(raw) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid min_date: expected YYYY-MM-DD"})
			return
		}
		filters.MinDate = raw
	}
	if raw := r.URL.Query().Get("max_date"); raw != "" {
		if !validDate(raw) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid max_date: expected YYYY-MM-DD"})
			return
		}
		filters.MaxDate = raw
	}

	hotels := h.service.GetAll(r.Context(), filters)
	writeJSON(w, http.StatusOK, hotels)
}

// GET /hotels/{id}
func (h *Handler) GetHotel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	hotel, ok := h.service.GetByID(r.Context(), id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, hotel)
}

// GET /hotels/{id}/rooms?check_in=2026-07-10&check_out=2026-07-12
func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	checkIn := r.URL.Query().Get("check_in")
	checkOut := r.URL.Query().Get("check_out")

	if checkIn != "" && !validDate(checkIn) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid check_in: expected YYYY-MM-DD"})
		return
	}
	if checkOut != "" && !validDate(checkOut) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid check_out: expected YYYY-MM-DD"})
		return
	}

	rooms, ok := h.service.GetRoomAvailability(r.Context(), id, checkIn, checkOut)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}
