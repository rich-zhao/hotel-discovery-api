package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rich-zhao/hotel-discovery-api/internal/hotels"
)

func ensureDB(connStr string) error {
	u, err := url.Parse(connStr)
	if err != nil {
		return err
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	u.Path = "/postgres"

	conn, err := pgx.Connect(context.Background(), u.String())
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer conn.Close(context.Background())

	var exists bool
	err = conn.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, dbName,
	).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		_, err = conn.Exec(context.Background(), `CREATE DATABASE `+dbName)
		if err != nil {
			return fmt.Errorf("create database: %w", err)
		}
		fmt.Printf("created database %q\n", dbName)
	}
	return nil
}

func main() {
	dataPath := flag.String("data", "data/hotels.json", "path to hotels.json")
	flag.Parse()

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL not set")
		os.Exit(1)
	}

	b, err := os.ReadFile(*dataPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read file: %v\n", err)
		os.Exit(1)
	}
	var hs []hotels.Hotel
	if err := json.Unmarshal(b, &hs); err != nil {
		fmt.Fprintf(os.Stderr, "parse json: %v\n", err)
		os.Exit(1)
	}

	if err := ensureDB(connStr); err != nil {
		fmt.Fprintf(os.Stderr, "create db: %v\n", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := hotels.Migrate(pool); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	inserted := 0
	for _, h := range hs {
		addrJSON, _ := json.Marshal(h.Address)
		contactJSON, _ := json.Marshal(h.Contact)
		policiesJSON, _ := json.Marshal(h.Policies)

		tx, err := pool.Begin(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "begin tx hotel %s: %v\n", h.ID, err)
			continue
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO hotels (id, name, description, star_rating, overall_rating, review_count, address, contact, amenities, policies)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (id) DO NOTHING`,
			h.ID, h.Name, h.Description, h.StarRating, h.OverallRating, h.ReviewCount,
			addrJSON, contactJSON, h.Amenities, policiesJSON,
		)
		if err != nil {
			tx.Rollback(ctx)
			fmt.Fprintf(os.Stderr, "insert hotel %s: %v\n", h.ID, err)
			continue
		}

		roomErr := false
		for _, r := range h.Rooms {
			_, err := tx.Exec(ctx, `
				INSERT INTO rooms (room_id, hotel_id, type, bed_type, bed_count, max_occupancy, square_footage, price_per_night, room_amenities, available_dates)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
				ON CONFLICT (room_id) DO NOTHING`,
				r.RoomID, h.ID, r.RoomType, r.BedType, r.BedCount, r.MaxOccupancy,
				r.SquareFeet, r.PricePerNight, r.RoomAmenities, r.AvailableDates,
			)
			if err != nil {
				fmt.Fprintf(os.Stderr, "insert room %s: %v\n", r.RoomID, err)
				roomErr = true
				break
			}
		}

		if roomErr {
			tx.Rollback(ctx)
			continue
		}

		if err := tx.Commit(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "commit hotel %s: %v\n", h.ID, err)
			continue
		}
		inserted++
	}
	fmt.Printf("seeded %d/%d hotels\n", inserted, len(hs))
}
