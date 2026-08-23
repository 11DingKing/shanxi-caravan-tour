package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

type Reports struct {
	Bookings store.Bookings
	Audits   store.Audits
}

func (s Reports) UserBookings(ctx context.Context, id string) ([]domain.Booking, error) {
	return s.Bookings.ListForUser(ctx, id)
}
func (s Reports) BookingAudit(ctx context.Context, id string) ([]domain.Audit, error) {
	return s.Audits.List(ctx, "booking", id)
}
