package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"sort"
	"time"
)

type Operations struct {
	Routes   store.Routes
	Camps    store.Camps
	Vehicles store.Vehicles
	Bookings store.Bookings
	Audits   store.Audits
}
type RouteSnapshot struct {
	Route      domain.Route
	Camps      []domain.Camp
	Vehicles   []domain.Vehicle
	Bookings   []domain.Booking
	CapturedAt time.Time
}

func (o Operations) Snapshot(ctx context.Context, routeID, userID string) (RouteSnapshot, error) {
	r, e := o.Routes.Get(ctx, routeID)
	if e != nil {
		return RouteSnapshot{}, e
	}
	c, e := o.Camps.ForRoute(ctx, routeID)
	if e != nil {
		return RouteSnapshot{}, e
	}
	v, e := o.Vehicles.Available(ctx)
	if e != nil {
		return RouteSnapshot{}, e
	}
	b, e := o.Bookings.ListForUser(ctx, userID)
	if e != nil {
		return RouteSnapshot{}, e
	}
	sort.Slice(b, func(i, j int) bool { return b[i].StartAt.Before(b[j].StartAt) })
	return RouteSnapshot{Route: r, Camps: c, Vehicles: v, Bookings: b, CapturedAt: time.Now()}, nil
}
func (o Operations) ValidateSnapshot(s RouteSnapshot) error {
	if s.Route.Status != domain.RoutePublished {
		return fmt.Errorf("route not published: %w", domain.ErrInvalidState)
	}
	if len(s.Camps) == 0 {
		return fmt.Errorf("route has no camp: %w", domain.ErrInvalidState)
	}
	for _, c := range s.Camps {
		if c.Occupied > c.Capacity {
			return fmt.Errorf("camp over capacity: %w", domain.ErrConflict)
		}
	}
	return nil
}
func (o Operations) CapacitySummary(s RouteSnapshot) map[string]int64 {
	out := map[string]int64{}
	for _, c := range s.Camps {
		out[c.ID] = c.Capacity - c.Occupied
	}
	return out
}
func (o Operations) VehicleSummary(s RouteSnapshot) map[domain.VehicleStatus]int {
	out := map[domain.VehicleStatus]int{}
	for _, v := range s.Vehicles {
		out[v.Status]++
	}
	return out
}
func (o Operations) BookingSummary(s RouteSnapshot) map[domain.BookingStatus]int {
	out := map[domain.BookingStatus]int{}
	for _, b := range s.Bookings {
		out[b.Status]++
	}
	return out
}
func (o Operations) NextDeparture(s RouteSnapshot) time.Time {
	var next time.Time
	for _, b := range s.Bookings {
		if b.StartAt.After(time.Now()) && (next.IsZero() || b.StartAt.Before(next)) {
			next = b.StartAt
		}
	}
	return next
}
func (o Operations) CanAcceptGuests(s RouteSnapshot, guests int64) bool {
	if guests < 1 {
		return false
	}
	for _, c := range s.Camps {
		if c.Status == domain.CampOpen && c.Capacity-c.Occupied >= guests {
			return true
		}
	}
	return false
}
func (o Operations) FindCamp(s RouteSnapshot, id string) (domain.Camp, error) {
	for _, c := range s.Camps {
		if c.ID == id {
			return c, nil
		}
	}
	return domain.Camp{}, domain.ErrNotFound
}
func (o Operations) FindVehicle(s RouteSnapshot, id string) (domain.Vehicle, error) {
	for _, v := range s.Vehicles {
		if v.ID == id {
			return v, nil
		}
	}
	return domain.Vehicle{}, domain.ErrNotFound
}
func (o Operations) RouteLabel(s RouteSnapshot) string {
	return fmt.Sprintf("%s · %s", s.Route.Region, s.Route.Name)
}
