package handler

import (
	"booking-service/internal/model"
	"booking-service/internal/redislock"
	"booking-service/internal/repo"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type BookingHandler struct {
	Repo   *repo.BookingRepo
	Locker *redislock.Locker
	DB     *sql.DB
}

func (h *BookingHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID  string   `json:"user_id"`
		ShowID  string   `json:"show_id"`
		SeatIDs []string `json:"seat_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	ok, err := h.Locker.TryLockSeats(ctx, req.ShowID, req.SeatIDs)
	if err != nil || !ok {
		http.Error(w, "Seats unavailable", http.StatusConflict)
		return
	}

	booking := &model.Booking{
		ID:        uuid.NewString(),
		UserID:    req.UserID,
		ShowID:    req.ShowID,
		SeatIDs:   req.SeatIDs,
		Status:    "CONFIRMED",
		CreatedAt: time.Now(),
	}

	if err := h.Repo.CreateBooking(booking); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(booking)
}
