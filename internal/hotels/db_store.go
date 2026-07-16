package hotels

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/000001_schema.up.sql
var schemaSQL string

type DBStore struct {
	db *pgxpool.Pool
}

func NewDBStore(connStr string) (*DBStore, error) {
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	s := &DBStore{db: pool}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *DBStore) migrate() error {
	return Migrate(s.db)
}

func Migrate(db *pgxpool.Pool) error {
	_, err := db.Exec(context.Background(), schemaSQL)
	return err
}

// fullMatchSQL returns a NOT EXISTS clause that requires every night in [$n::date, $n+1::date)
// to be present in datesCol (e.g. "r.available_dates" or "available_dates").
func fullMatchSQL(n int, datesCol string) string {
	return fmt.Sprintf(`NOT EXISTS (
				SELECT generate_series($%d::date, $%d::date - '1 day'::interval, '1 day'::interval)::date
				EXCEPT
				SELECT unnest(%s)::date
			)`, n, n+1, datesCol)
}

func (s *DBStore) GetAll(ctx context.Context, f Filters) []Hotel {
	ids := s.matchingHotelIDs(ctx, f)
	if len(ids) == 0 {
		return []Hotel{}
	}
	return s.fetchHotels(ctx, ids)
}

func (s *DBStore) matchingHotelIDs(ctx context.Context, f Filters) []string {
	var conds []string
	var args []any
	n := 1

	if f.City != nil {
		conds = append(conds, fmt.Sprintf("h.address->>'city' = $%d", n))
		args = append(args, *f.City)
		n++
	}
	if len(f.StarRating) > 0 {
		conds = append(conds, fmt.Sprintf("h.star_rating = ANY($%d)", n))
		args = append(args, f.StarRating)
		n++
	}
	if len(f.Amenities) > 0 {
		conds = append(conds, fmt.Sprintf("h.amenities @> $%d", n))
		args = append(args, f.Amenities)
		n++
	}

	roomSub := `EXISTS (SELECT 1 FROM rooms r WHERE r.hotel_id = h.id`
	if f.MinPrice != nil {
		roomSub += fmt.Sprintf(` AND r.price_per_night >= $%d`, n)
		args = append(args, *f.MinPrice)
		n++
	}
	if f.MaxPrice != nil {
		roomSub += fmt.Sprintf(` AND r.price_per_night <= $%d`, n)
		args = append(args, *f.MaxPrice)
		n++
	}

	if f.MinDate != "" && f.MaxDate != "" {
		roomSub += " AND " + fullMatchSQL(n, "r.available_dates")
		args = append(args, f.MinDate, f.MaxDate)
		n += 2
	} else if f.MinDate != "" || f.MaxDate != "" {
		minD := f.MinDate
		maxD := f.MaxDate
		if minD == "" {
			minD = "0001-01-01"
		}
		if maxD == "" {
			maxD = "9999-12-31"
		}
		roomSub += fmt.Sprintf(
			` AND EXISTS (SELECT 1 FROM unnest(r.available_dates) AS dt WHERE dt >= $%d AND dt <= $%d)`,
			n, n+1,
		)
		args = append(args, minD, maxD)
		n += 2
	}
	roomSub += ")"
	conds = append(conds, roomSub)

	where := "1=1"
	if len(conds) > 0 {
		where = strings.Join(conds, " AND ")
	}

	rows, err := s.db.Query(ctx,
		fmt.Sprintf(`SELECT h.id FROM hotels h WHERE %s ORDER BY h.id`, where),
		args...,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil
	}
	return ids
}

func (s *DBStore) fetchHotels(ctx context.Context, ids []string) []Hotel {
	hRows, err := s.db.Query(ctx, `
		SELECT id, name, description, star_rating, overall_rating, review_count,
		       address, contact, amenities, policies
		FROM hotels WHERE id = ANY($1) ORDER BY id`, ids)
	if err != nil {
		return []Hotel{}
	}
	defer hRows.Close()

	hotels := []Hotel{}
	hotelIdx := map[string]int{}
	for hRows.Next() {
		var h Hotel
		var addrJSON, contactJSON, policiesJSON []byte
		if err := hRows.Scan(
			&h.ID, &h.Name, &h.Description, &h.StarRating, &h.OverallRating, &h.ReviewCount,
			&addrJSON, &contactJSON, &h.Amenities, &policiesJSON,
		); err != nil {
			continue
		}
		if err := json.Unmarshal(addrJSON, &h.Address); err != nil {
			continue
		}
		if err := json.Unmarshal(contactJSON, &h.Contact); err != nil {
			continue
		}
		if err := json.Unmarshal(policiesJSON, &h.Policies); err != nil {
			continue
		}
		h.Rooms = []Room{}
		hotelIdx[h.ID] = len(hotels)
		hotels = append(hotels, h)
	}
	if err := hRows.Err(); err != nil {
		return []Hotel{}
	}

	if len(hotels) == 0 {
		return []Hotel{}
	}

	rRows, err := s.db.Query(ctx, `
		SELECT hotel_id, room_id, type, bed_type, bed_count, max_occupancy,
		       square_footage, price_per_night, room_amenities, available_dates
		FROM rooms WHERE hotel_id = ANY($1) ORDER BY hotel_id, room_id`, ids)
	if err != nil {
		return hotels
	}
	defer rRows.Close()

	for rRows.Next() {
		var r Room
		var hotelID string
		if err := rRows.Scan(
			&hotelID, &r.RoomID, &r.RoomType, &r.BedType, &r.BedCount, &r.MaxOccupancy,
			&r.SquareFeet, &r.PricePerNight, &r.RoomAmenities, &r.AvailableDates,
		); err != nil {
			continue
		}
		if idx, ok := hotelIdx[hotelID]; ok {
			hotels[idx].Rooms = append(hotels[idx].Rooms, r)
		}
	}
	if err := rRows.Err(); err != nil {
		return hotels
	}
	return hotels
}

func (s *DBStore) GetByID(ctx context.Context, id string) (*Hotel, bool) {
	hotels := s.fetchHotels(ctx, []string{id})
	if len(hotels) == 0 {
		return nil, false
	}
	return &hotels[0], true
}

func (s *DBStore) GetRoomAvailability(ctx context.Context, hotelID string, checkIn, checkOut string) ([]Room, bool) {
	var exists bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM hotels WHERE id = $1)`, hotelID).Scan(&exists); err != nil || !exists {
		return nil, false
	}

	var conds []string
	var args []any
	n := 1

	conds = append(conds, fmt.Sprintf("hotel_id = $%d", n))
	args = append(args, hotelID)
	n++

	if checkIn != "" && checkOut != "" {
		conds = append(conds, fullMatchSQL(n, "available_dates"))
		args = append(args, checkIn, checkOut)
		n += 2
	} else if checkIn != "" || checkOut != "" {
		minD := checkIn
		maxD := checkOut
		if minD == "" {
			minD = "0001-01-01"
		}
		if maxD == "" {
			maxD = "9999-12-31"
		}
		conds = append(conds, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM unnest(available_dates) AS dt WHERE dt >= $%d AND dt <= $%d)`,
			n, n+1,
		))
		args = append(args, minD, maxD)
		n += 2
	}

	rows, err := s.db.Query(ctx, fmt.Sprintf(`
		SELECT room_id, type, bed_type, bed_count, max_occupancy,
		       square_footage, price_per_night, room_amenities, available_dates
		FROM rooms WHERE %s ORDER BY room_id`, strings.Join(conds, " AND ")), args...)
	if err != nil {
		return []Room{}, true
	}
	defer rows.Close()

	rooms := []Room{}
	for rows.Next() {
		var r Room
		if err := rows.Scan(
			&r.RoomID, &r.RoomType, &r.BedType, &r.BedCount, &r.MaxOccupancy,
			&r.SquareFeet, &r.PricePerNight, &r.RoomAmenities, &r.AvailableDates,
		); err != nil {
			continue
		}
		rooms = append(rooms, r)
	}
	if err := rows.Err(); err != nil {
		return []Room{}, true
	}
	return rooms, true
}
