package repo

import (
	"booking-service/internal/model"
	"database/sql"
	"encoding/json"
)

type BookingRepo struct {
	DB *sql.DB
}

func (r *BookingRepo) CreateBooking(b *model.Booking) error {
	seatIDs, _ := json.Marshal(b.SeatIDs)
	_, err := r.DB.Exec(
		`INSERT INTO bookings (id, user_id, show_id, seat_ids, status, created_at)
         VALUES ($1,$2,$3,$4,$5,$6)`,
		b.ID, b.UserID, b.ShowID, string(seatIDs), b.Status, b.CreatedAt,
	)
	return err
}
