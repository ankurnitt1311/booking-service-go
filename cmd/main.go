package main

import (
	"booking-service/internal/handler"
	"booking-service/internal/redislock"
	"booking-service/internal/repo"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal(err)
	}

	repo := &repo.BookingRepo{DB: db}
	locker := &redislock.Locker{Rdb: rdb}
	h := &handler.BookingHandler{Repo: repo, Locker: locker, DB: db}

	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods("GET")
	r.HandleFunc("/bookings", h.CreateBooking).Methods("POST")

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	fmt.Println("Server running on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
