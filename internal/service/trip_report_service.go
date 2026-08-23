package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"time"
)

type TripReport struct {
	ID           string
	RouteID      string
	PeriodStart  time.Time
	PeriodEnd    time.Time
	Bookings     int
	Confirmed    int
	Cancelled    int
	Guests       int
	RevenueCents int64
	Utilization  float64
	GeneratedAt  time.Time
}
type TripReportService struct{ Metrics *Metrics }

func NewTripReportService() *TripReportService { return &TripReportService{Metrics: NewMetrics()} }
func (s *TripReportService) Build(ctx context.Context, routeID string, bookings []domain.Booking, start, end time.Time) (TripReport, error) {
	select {
	case <-ctx.Done():
		return TripReport{}, ctx.Err()
	default:
	}
	report := TripReport{ID: routeID + "-" + start.Format("20060102"), RouteID: routeID, PeriodStart: start, PeriodEnd: end, GeneratedAt: time.Now()}
	for _, b := range bookings {
		if b.RouteID != routeID || b.StartAt.Before(start) || b.StartAt.After(end) {
			continue
		}
		report.Bookings++
		report.Guests += b.Guests
		switch b.Status {
		case domain.BookingConfirmed, domain.BookingCheckedIn, domain.BookingCompleted:
			report.Confirmed++
			report.RevenueCents += int64(b.Guests) * 120000
		case domain.BookingCancelled:
			report.Cancelled++
		}
	}
	if report.Bookings > 0 {
		report.Utilization = float64(report.Confirmed) / float64(report.Bookings)
	}
	s.Metrics.Observe("trip.bookings", float64(report.Bookings))
	s.Metrics.Observe("trip.guests", float64(report.Guests))
	return report, nil
}
func (s *TripReportService) Compare(current, previous TripReport) map[string]float64 {
	return map[string]float64{"bookings_delta": float64(current.Bookings - previous.Bookings), "guests_delta": float64(current.Guests - previous.Guests), "revenue_delta": float64(current.RevenueCents - previous.RevenueCents), "utilization_delta": current.Utilization - previous.Utilization}
}
func (s *TripReportService) Daily(ctx context.Context, routeID string, bookings []domain.Booking, day time.Time) (TripReport, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	return s.Build(ctx, routeID, bookings, start, start.Add(24*time.Hour))
}
func (s *TripReportService) Weekly(ctx context.Context, routeID string, bookings []domain.Booking, day time.Time) ([]TripReport, error) {
	start := day.AddDate(0, 0, -int(day.Weekday()))
	out := []TripReport{}
	for i := 0; i < 7; i++ {
		report, err := s.Daily(ctx, routeID, bookings, start.AddDate(0, 0, i))
		if err != nil {
			return nil, err
		}
		out = append(out, report)
	}
	return out, nil
}
func (s *TripReportService) RankRoutes(reports []TripReport) []TripReport {
	out := append([]TripReport(nil), reports...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].RevenueCents == out[j].RevenueCents {
			return out[i].Bookings > out[j].Bookings
		}
		return out[i].RevenueCents > out[j].RevenueCents
	})
	return out
}
func (s *TripReportService) ActiveRatio(report TripReport) float64 {
	if report.Bookings == 0 {
		return 0
	}
	return float64(report.Confirmed) / float64(report.Bookings)
}
func (s *TripReportService) CancellationRatio(report TripReport) float64 {
	if report.Bookings == 0 {
		return 0
	}
	return float64(report.Cancelled) / float64(report.Bookings)
}
func (s *TripReportService) AverageGuests(report TripReport) float64 {
	if report.Bookings == 0 {
		return 0
	}
	return float64(report.Guests) / float64(report.Bookings)
}
func (s *TripReportService) AverageRevenue(report TripReport) float64 {
	if report.Confirmed == 0 {
		return 0
	}
	return float64(report.RevenueCents) / float64(report.Confirmed)
}
func (s *TripReportService) Merge(reports []TripReport) TripReport {
	out := TripReport{}
	for _, report := range reports {
		out.RouteID = report.RouteID
		out.Bookings += report.Bookings
		out.Confirmed += report.Confirmed
		out.Cancelled += report.Cancelled
		out.Guests += report.Guests
		out.RevenueCents += report.RevenueCents
		if out.PeriodStart.IsZero() || report.PeriodStart.Before(out.PeriodStart) {
			out.PeriodStart = report.PeriodStart
		}
		if report.PeriodEnd.After(out.PeriodEnd) {
			out.PeriodEnd = report.PeriodEnd
		}
	}
	out.Utilization = s.ActiveRatio(out)
	out.GeneratedAt = time.Now()
	return out
}
func (s *TripReportService) Validate(report TripReport) error {
	if report.RouteID == "" || report.PeriodEnd.Before(report.PeriodStart) {
		return domain.ErrInvalidState
	}
	if report.Confirmed+report.Cancelled > report.Bookings {
		return domain.ErrConflict
	}
	return nil
}
func (s *TripReportService) Snapshot() []MetricPoint { return s.Metrics.Snapshot() }
