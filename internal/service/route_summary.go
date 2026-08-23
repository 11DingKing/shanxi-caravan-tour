package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"time"
)

type RouteSummary struct {
	RouteID, Name, Region, Status                         string
	CampCount, VehicleCount, BookingCount, ActiveBookings int
	Capacity, Occupied                                    int64
	GeneratedAt                                           time.Time
}

func BuildRouteSummary(ctx context.Context, route domain.Route, camps []domain.Camp, vehicles []domain.Vehicle, bookings []domain.Booking) (RouteSummary, error) {
	select {
	case <-ctx.Done():
		return RouteSummary{}, ctx.Err()
	default:
	}
	s := RouteSummary{RouteID: route.ID, Name: route.Name, Region: route.Region, Status: string(route.Status), GeneratedAt: time.Now()}
	for _, c := range camps {
		s.CampCount++
		s.Capacity += c.Capacity
		s.Occupied += c.Occupied
	}
	s.VehicleCount = len(vehicles)
	for _, b := range bookings {
		if b.RouteID != route.ID {
			continue
		}
		s.BookingCount++
		switch b.Status {
		case domain.BookingPending, domain.BookingConfirmed, domain.BookingCheckedIn:
			s.ActiveBookings++
		}
	}
	return s, nil
}
func (s RouteSummary) Utilization() float64 {
	if s.Capacity <= 0 {
		return 0
	}
	return float64(s.Occupied) / float64(s.Capacity)
}
func (s RouteSummary) BookingRate() float64 {
	if s.CampCount <= 0 {
		return 0
	}
	return float64(s.ActiveBookings) / float64(s.CampCount)
}
func (s RouteSummary) Healthy() bool {
	return s.Status == string(domain.RoutePublished) && s.CampCount > 0 && s.Capacity >= s.Occupied
}
func (s RouteSummary) CapacityRemaining() int64 {
	if s.Capacity <= s.Occupied {
		return 0
	}
	return s.Capacity - s.Occupied
}
func (s RouteSummary) Labels() map[string]string {
	return map[string]string{"route_id": s.RouteID, "region": s.Region, "status": s.Status}
}
func SortRouteSummaries(xs []RouteSummary) []RouteSummary {
	out := append([]RouteSummary(nil), xs...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].ActiveBookings == out[j].ActiveBookings {
			return out[i].Name < out[j].Name
		}
		return out[i].ActiveBookings > out[j].ActiveBookings
	})
	return out
}
func FilterHealthyRoutes(xs []RouteSummary) []RouteSummary {
	out := []RouteSummary{}
	for _, x := range xs {
		if x.Healthy() {
			out = append(out, x)
		}
	}
	return out
}
func GroupByRegion(xs []RouteSummary) map[string][]RouteSummary {
	out := map[string][]RouteSummary{}
	for _, x := range xs {
		out[x.Region] = append(out[x.Region], x)
	}
	return out
}
func TotalCapacity(xs []RouteSummary) int64 {
	n := int64(0)
	for _, x := range xs {
		n += x.Capacity
	}
	return n
}
func TotalOccupied(xs []RouteSummary) int64 {
	n := int64(0)
	for _, x := range xs {
		n += x.Occupied
	}
	return n
}
func AverageUtilization(xs []RouteSummary) float64 {
	if len(xs) == 0 {
		return 0
	}
	n := 0.0
	for _, x := range xs {
		n += x.Utilization()
	}
	return n / float64(len(xs))
}
func SummaryAt(xs []RouteSummary, routeID string) (RouteSummary, bool) {
	for _, x := range xs {
		if x.RouteID == routeID {
			return x, true
		}
	}
	return RouteSummary{}, false
}
func MergeSummaries(xs []RouteSummary) RouteSummary {
	out := RouteSummary{GeneratedAt: time.Now()}
	for _, x := range xs {
		out.CampCount += x.CampCount
		out.VehicleCount += x.VehicleCount
		out.BookingCount += x.BookingCount
		out.ActiveBookings += x.ActiveBookings
		out.Capacity += x.Capacity
		out.Occupied += x.Occupied
	}
	return out
}
