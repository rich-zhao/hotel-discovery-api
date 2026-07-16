package hotels

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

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

// GET /hotels?city=&star_rating=3,4&min_price=&max_price=&amenities=pool,spa&min_date=2026-07-10&max_date=2026-07-12
func (h *Handler) ListHotels(w http.ResponseWriter, r *http.Request) {
	filters := Filters{}

	if city := strings.TrimSpace(r.URL.Query().Get("city")); city != "" {
		filters.City = &city
	}
	if starRating := r.URL.Query().Get("star_rating"); starRating != "" {
		for _, s := range strings.Split(starRating, ",") {
			if rating, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				filters.StarRating = append(filters.StarRating, rating)
			}
		}
	}
	if minPrice := r.URL.Query().Get("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filters.MinPrice = &price
		}
	}
	if maxPrice := r.URL.Query().Get("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filters.MaxPrice = &price
		}
	}
	if amenities := r.URL.Query().Get("amenities"); amenities != "" {
		for _, a := range strings.Split(amenities, ",") {
			if a = strings.TrimSpace(a); a != "" {
				filters.Amenities = append(filters.Amenities, a)
			}
		}
	}
	filters.MinDate = r.URL.Query().Get("min_date")
	filters.MaxDate = r.URL.Query().Get("max_date")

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

	rooms, ok := h.service.GetRoomAvailability(r.Context(), id, checkIn, checkOut)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}
