package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
	"time"
)

func setupBooking(t *testing.T) (Bookings, domain.User) {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','U','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','Shanxi','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','C',4,'open',datetime('now'))`)
	tx := &store.TxRunner{DB: db}
	return Bookings{DB: tx, Bookings: store.Bookings{DB: db}, Camps: store.Camps{DB: db}, Vehicles: store.Vehicles{DB: db}, Payments: store.Payments{DB: db}, Jobs: store.Jobs{DB: db}}, domain.User{ID: "u", Role: domain.RoleTraveler}
}
func TestBookingCreateAndCancel(t *testing.T) {
	s, u := setupBooking(t)
	b, e := s.Create(context.Background(), u, "r", "c", "", "id-key", 2, time.Now().Add(time.Hour), time.Now().Add(2*time.Hour))
	if e != nil {
		t.Fatal(e)
	}
	if b.Status != domain.BookingPending {
		t.Fatal(b.Status)
	}
	if e = s.Cancel(context.Background(), b.ID, u); e != nil {
		t.Fatal(e)
	}
	got, e := s.Bookings.Get(context.Background(), b.ID)
	if e != nil || got.Status != domain.BookingCancelled {
		t.Fatalf("%+v %v", got, e)
	}
	camp, _ := s.Camps.Get(context.Background(), "c")
	if camp.Occupied != 0 {
		t.Fatalf("leaked occupancy %d", camp.Occupied)
	}
}
func TestBookingIdempotentCreate(t *testing.T) {
	s, u := setupBooking(t)
	start := time.Now().Add(time.Hour)
	a, _ := s.Create(context.Background(), u, "r", "c", "", "same", 1, start, start.Add(time.Hour))
	b, e := s.Create(context.Background(), u, "r", "c", "", "same", 1, start, start.Add(time.Hour))
	if e != nil || a.ID != b.ID {
		t.Fatalf("%+v %+v %v", a, b, e)
	}
}
