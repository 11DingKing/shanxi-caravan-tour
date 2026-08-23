package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Bookings struct {
	DB       *store.TxRunner
	Bookings store.Bookings
	Camps    store.Camps
	Vehicles store.Vehicles
	Payments store.Payments
	Audits   store.Audits
	Jobs     store.Jobs
}

func (s Bookings) Create(ctx context.Context, user domain.User, route, camp, vehicle, key string, guests int, start, end time.Time) (domain.Booking, error) {
	if e := domain.ValidWindow(start, end); e != nil {
		return domain.Booking{}, e
	}
	if guests < 1 {
		return domain.Booking{}, domain.ErrInvalidState
	}
	if !domain.Allowed(user.Role, "create-booking") {
		return domain.Booking{}, domain.ErrUnauthorized
	}
	if old, e := s.Bookings.ByKey(ctx, key); e == nil {
		return old, nil
	}
	now := time.Now()
	b := domain.Booking{ID: fmt.Sprintf("bk-%d", now.UnixNano()), UserID: user.ID, RouteID: route, CampID: camp, VehicleID: vehicle, Status: domain.BookingPending, Guests: guests, IdempotencyKey: key, StartAt: start, EndAt: end, Version: 1, CreatedAt: now, UpdatedAt: now}
	p := domain.Payment{ID: "pay-" + b.ID, BookingID: b.ID, AmountCents: int64(guests) * 120000, Status: domain.PaymentPending, CreatedAt: now, UpdatedAt: now}
	j := domain.Job{ID: "job-" + b.ID, Kind: "booking-expiry", Payload: b.ID, Status: "queued", RunAfter: end, CreatedAt: now, UpdatedAt: now}
	var vehicleState domain.Vehicle
	if vehicle != "" {
		var err error
		vehicleState, err = s.Vehicles.Get(ctx, vehicle)
		if err != nil {
			return b, err
		}
	}
	vehicleValue := any(vehicle)
	if vehicle == "" {
		vehicleValue = nil
	}
	e := s.DB.With(ctx, func(tx *sql.Tx) error {
		if e := s.Camps.Reserve(ctx, tx, camp, guests); e != nil {
			return e
		}
		if vehicle != "" {
			if e := s.Vehicles.SetStatus(ctx, tx, vehicle, vehicleState.Status, domain.VehicleReserved, vehicleState.Version); e != nil {
				return e
			}
		}
		if _, e := tx.ExecContext(ctx, `INSERT INTO bookings(id,user_id,route_id,camp_id,vehicle_id,status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, b.ID, b.UserID, b.RouteID, b.CampID, vehicleValue, b.Status, b.Guests, b.IdempotencyKey, b.StartAt.UTC().Format(time.RFC3339), b.EndAt.UTC().Format(time.RFC3339), b.Version, b.CreatedAt.UTC().Format(time.RFC3339), b.UpdatedAt.UTC().Format(time.RFC3339)); e != nil {
			return e
		}
		if e := s.Payments.Create(ctx, tx, p); e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		return b, fmt.Errorf("create booking: %w", e)
	}
	if e = s.Jobs.EnqueueStandalone(ctx, j); e != nil {
		return b, fmt.Errorf("enqueue booking expiry: %w", e)
	}
	return b, nil
}
func (s Bookings) Confirm(ctx context.Context, id string, actor domain.User) (domain.Booking, error) {
	if e := s.Authz(ctx, actor, "confirm-booking"); e != nil {
		return domain.Booking{}, e
	}
	b, e := s.Bookings.Get(ctx, id)
	if e != nil {
		return b, e
	}
	if !domain.CanTransitionBooking(b.Status, domain.BookingConfirmed) {
		return b, domain.ErrInvalidState
	}
	e = s.DB.With(ctx, func(tx *sql.Tx) error {
		return s.Bookings.Transition(ctx, tx, id, b.Status, domain.BookingConfirmed, b.Version)
	})
	if e != nil {
		return b, e
	}
	b.Status = domain.BookingConfirmed
	return b, nil
}
func (s Bookings) Cancel(ctx context.Context, id string, actor domain.User) error {
	if e := s.Authz(ctx, actor, "cancel-booking"); e != nil {
		return e
	}
	b, e := s.Bookings.Get(ctx, id)
	if e != nil {
		return e
	}
	if !domain.CanTransitionBooking(b.Status, domain.BookingCancelled) {
		return domain.ErrInvalidState
	}
	return s.DB.With(ctx, func(tx *sql.Tx) error {
		if e := s.Bookings.Transition(ctx, tx, id, b.Status, domain.BookingCancelled, b.Version); e != nil {
			return e
		}
		if e := s.Camps.Release(ctx, tx, b.CampID, b.Guests); e != nil {
			return e
		}
		if b.VehicleID != "" {
			v, e := s.Vehicles.Get(ctx, b.VehicleID)
			if e != nil {
				return e
			}
			if e = s.Vehicles.SetStatus(ctx, tx, b.VehicleID, v.Status, domain.VehicleReady, v.Version); e != nil {
				return e
			}
		}
		return nil
	})
}
func (s Bookings) Authz(ctx context.Context, u domain.User, action string) error {
	if u.ID == "" {
		return errors.New("missing actor")
	}
	return nil
}
