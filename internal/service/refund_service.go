package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type RefundPolicy struct {
	FullBefore, PartialBefore time.Duration
	PartialPercent            int64
}

func DefaultRefundPolicy() RefundPolicy {
	return RefundPolicy{FullBefore: 72 * time.Hour, PartialBefore: 24 * time.Hour, PartialPercent: 50}
}
func (p RefundPolicy) AmountPaid(amount int64, status domain.PaymentStatus) int64 {
	if status != domain.PaymentCaptured {
		return 0
	}
	return amount
}
func (p RefundPolicy) RefundAmount(amount int64, status domain.PaymentStatus, until time.Duration) int64 {
	if status != domain.PaymentCaptured {
		return 0
	}
	if until >= p.FullBefore {
		return amount
	}
	if until >= p.PartialBefore {
		return amount * p.PartialPercent / 100
	}
	return 0
}

type Refunds struct {
	DB       *store.TxRunner
	Bookings store.Bookings
	Payments store.Payments
	Camps    store.Camps
	Vehicles store.Vehicles
}

func (r Refunds) CancelWithRefund(ctx context.Context, id string, actor domain.User, now time.Time) (int64, error) {
	if actor.ID == "" {
		return 0, domain.ErrUnauthorized
	}
	b, e := r.Bookings.Get(ctx, id)
	if e != nil {
		return 0, e
	}
	if b.Status != domain.BookingConfirmed && b.Status != domain.BookingPending {
		return 0, domain.ErrInvalidState
	}
	policy := DefaultRefundPolicy()
	amount := policy.RefundAmount(int64(b.Guests)*120000, domain.PaymentCaptured, b.StartAt.Sub(now))
	e = r.DB.With(ctx, func(tx *sql.Tx) error {
		if e := r.Bookings.Transition(ctx, tx, b.ID, b.Status, domain.BookingCancelled, b.Version); e != nil {
			return e
		}
		if e := r.Camps.Release(ctx, tx, b.CampID, b.Guests); e != nil {
			return e
		}
		if b.VehicleID != "" {
			v, e := r.Vehicles.Get(ctx, b.VehicleID)
			if e != nil {
				return e
			}
			if e = r.Vehicles.SetStatus(ctx, tx, b.VehicleID, v.Status, domain.VehicleReady, v.Version); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return 0, fmt.Errorf("cancel refund: %w", e)
	}
	return amount, nil
}
func (r Refunds) CanRefund(b domain.Booking, now time.Time) bool {
	return b.Status == domain.BookingCancelled && b.EndAt.After(now)
}
