package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

type Payments struct {
	DB       *store.TxRunner
	Bookings store.Bookings
	Payments store.Payments
}

func (s Payments) Capture(ctx context.Context, id, provider string) error {
	b, e := s.Bookings.Get(ctx, id)
	if e != nil {
		return e
	}
	if b.Status != domain.BookingPending {
		return domain.ErrInvalidState
	}
	if e = s.Payments.SetStatusStandalone(ctx, "pay-"+b.ID, domain.PaymentPending, domain.PaymentCaptured, provider); e != nil {
		return fmt.Errorf("capture: %w", e)
	}
	return s.DB.With(ctx, func(tx *sql.Tx) error {
		return s.Bookings.Transition(ctx, tx, b.ID, b.Status, domain.BookingConfirmed, b.Version)
	})
}
func (s Payments) Refund(ctx context.Context, id string) error {
	b, e := s.Bookings.Get(ctx, id)
	if e != nil {
		return e
	}
	if b.Status != domain.BookingCancelled {
		return domain.ErrInvalidState
	}
	return nil
}
