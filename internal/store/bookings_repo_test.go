package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestBookingIdempotencyLookup(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','u','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','r','x','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','c',5,'open',datetime('now'))`)
	r := Bookings{DB: db}
	tx, _ := db.Begin()
	b := domain.Booking{ID: "b", UserID: "u", RouteID: "r", CampID: "c", Status: domain.BookingPending, Guests: 1, IdempotencyKey: "k", StartAt: time.Now().Add(time.Hour), EndAt: time.Now().Add(2 * time.Hour), Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if e := r.Create(context.Background(), tx, b); e != nil {
		t.Fatal(e)
	}
	tx.Commit()
	got, e := r.ByKey(context.Background(), "k")
	if e != nil || got.ID != "b" {
		t.Fatalf("%+v %v", got, e)
	}
}
