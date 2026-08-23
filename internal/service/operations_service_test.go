package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
	"time"
)

func TestOperationsSnapshot(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','Route','Shanxi','published',datetime('now'))`)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','User','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','Camp',5,'open',datetime('now'))`)
	s := Operations{Routes: store.Routes{DB: db}, Camps: store.Camps{DB: db}, Vehicles: store.Vehicles{DB: db}, Bookings: store.Bookings{DB: db}}
	snap, e := s.Snapshot(context.Background(), "r", "u")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ValidateSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	if !s.CanAcceptGuests(snap, 3) {
		t.Fatal("capacity unavailable")
	}
	if s.RouteLabel(snap) != "Shanxi · Route" {
		t.Fatal(s.RouteLabel(snap))
	}
	if _, e = s.FindCamp(snap, "missing"); e != domain.ErrNotFound {
		t.Fatal(e)
	}
}
func TestOperationsSummaries(t *testing.T) {
	s := Operations{}
	snap := RouteSnapshot{Camps: []domain.Camp{{ID: "a", Capacity: 4, Occupied: 1}, {ID: "b", Capacity: 3, Occupied: 3}}, Vehicles: []domain.Vehicle{{Status: domain.VehicleReady}, {Status: domain.VehicleMaintenance}}, Bookings: []domain.Booking{{Status: domain.BookingPending}, {Status: domain.BookingConfirmed}}}
	if s.CapacitySummary(snap)["a"] != 3 {
		t.Fatal("capacity")
	}
	if s.VehicleSummary(snap)[domain.VehicleReady] != 1 {
		t.Fatal("vehicles")
	}
	if s.BookingSummary(snap)[domain.BookingPending] != 1 {
		t.Fatal("bookings")
	}
}
func TestNextDeparture(t *testing.T) {
	s := Operations{}
	snap := RouteSnapshot{Bookings: []domain.Booking{{StartAt: time.Now().Add(3 * time.Hour)}, {StartAt: time.Now().Add(time.Hour)}}}
	if s.NextDeparture(snap).IsZero() {
		t.Fatal("missing departure")
	}
}
