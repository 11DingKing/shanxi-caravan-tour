package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type QueryService struct {
	Bookings store.Bookings
	Audits   store.Audits
	Jobs     store.Jobs
}

func (s QueryService) SearchBookings(ctx context.Context, q store.BookingQuery) (store.BookingPage, error) {
	return s.Bookings.Query(ctx, q)
}
func (s QueryService) OverlappingGuests(ctx context.Context, w store.CapacityWindow) (int, error) {
	return s.Bookings.Overlaps(ctx, w)
}
func (s QueryService) RecentAudits(ctx context.Context, limit int) ([]domain.Audit, error) {
	return s.Audits.Recent(ctx, limit)
}
func (s QueryService) SinceAudits(ctx context.Context, at time.Time) ([]domain.Audit, error) {
	return s.Audits.Since(ctx, at)
}
func (s QueryService) PendingJobs(ctx context.Context) int { return s.Jobs.Pending(ctx) }
