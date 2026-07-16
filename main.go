package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rich-zhao/hotel-discovery-api/internal/hotels"
)

func main() {
	var (
		store hotels.HotelService
		err   error
	)

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		fmt.Println("Using PostgreSQL store")
		store, err = hotels.NewDBStore(dbURL)
	} else {
		fmt.Println("Using JSON store")
		store, err = hotels.NewJSONStore("data/hotels.json")
	}
	if err != nil {
		log.Fatalf("store init: %v", err)
	}

	h := hotels.NewHandler(store)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/hotels", h.ListHotels)
	r.Get("/hotels/{id}", h.GetHotel)
	r.Get("/hotels/{id}/rooms", h.ListRooms)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3333"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	done := make(chan struct{})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
		close(done)
	}()

	fmt.Printf("Server running on :%s\n", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
	<-done
}
