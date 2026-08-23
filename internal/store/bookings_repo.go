package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"time"
)

type Bookings struct{ DB *sql.DB }

func (r Bookings) Create(ctx context.Context, tx *sql.Tx, x domain.Booking) error {
	var vehicle any = x.VehicleID
	if x.VehicleID == "" {
		vehicle = nil
	}
	_, e := tx.ExecContext(ctx, `INSERT INTO bookings(id,user_id,route_id,camp_id,vehicle_id,status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, x.ID, x.UserID, x.RouteID, x.CampID, vehicle, x.Status, x.Guests, x.IdempotencyKey, x.StartAt.UTC().Format(time.RFC3339), x.EndAt.UTC().Format(time.RFC3339), x.Version, x.CreatedAt.UTC().Format(time.RFC3339), x.UpdatedAt.UTC().Format(time.RFC3339))
	return e
}
func (r Bookings) ByKey(ctx context.Context, key string) (domain.Booking, error) {
	return r.scan(ctx, `SELECT id,user_id,route_id,camp_id,COALESCE(vehicle_id,''),status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at FROM bookings WHERE idempotency_key=?`, key)
}
func (r Bookings) Get(ctx context.Context, id string) (domain.Booking, error) {
	return r.scan(ctx, `SELECT id,user_id,route_id,camp_id,COALESCE(vehicle_id,''),status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at FROM bookings WHERE id=?`, id)
}
func (r Bookings) scan(ctx context.Context, q string, arg any) (domain.Booking, error) {
	var x domain.Booking
	var a, b, c, d string
	e := r.DB.QueryRowContext(ctx, q, arg).Scan(&x.ID, &x.UserID, &x.RouteID, &x.CampID, &x.VehicleID, &x.Status, &x.Guests, &x.IdempotencyKey, &a, &b, &x.Version, &c, &d)
	if e == sql.ErrNoRows {
		return x, domain.ErrNotFound
	}
	if e != nil {
		return x, fmt.Errorf("booking: %w", e)
	}
	x.StartAt, _ = time.Parse(time.RFC3339, a)
	x.EndAt, _ = time.Parse(time.RFC3339, b)
	x.CreatedAt, _ = time.Parse(time.RFC3339, c)
	x.UpdatedAt, _ = time.Parse(time.RFC3339, d)
	return x, nil
}
func (r Bookings) Transition(ctx context.Context, tx *sql.Tx, id string, from, to domain.BookingStatus, version int64) error {
	res, e := tx.ExecContext(ctx, `UPDATE bookings SET status=?,version=version+1,updated_at=? WHERE id=? AND status=? AND version=?`, to, time.Now().UTC().Format(time.RFC3339), id, from, version)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (r Bookings) ListForUser(ctx context.Context, user string) ([]domain.Booking, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,user_id,route_id,camp_id,COALESCE(vehicle_id,''),status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at FROM bookings WHERE user_id=? ORDER BY start_at DESC`, user)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Booking{}
	for rows.Next() {
		var x domain.Booking
		var a, b, c, d string
		if e = rows.Scan(&x.ID, &x.UserID, &x.RouteID, &x.CampID, &x.VehicleID, &x.Status, &x.Guests, &x.IdempotencyKey, &a, &b, &x.Version, &c, &d); e != nil {
			return nil, e
		}
		x.StartAt, _ = time.Parse(time.RFC3339, a)
		x.EndAt, _ = time.Parse(time.RFC3339, b)
		x.CreatedAt, _ = time.Parse(time.RFC3339, c)
		x.UpdatedAt, _ = time.Parse(time.RFC3339, d)
		out = append(out, x)
	}
	return out, rows.Err()
}
