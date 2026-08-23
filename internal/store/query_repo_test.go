package store

import (
	"context"
	"testing"
	"time"
)

func TestBookingQueryFiltersAndPages(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','U','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','x','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','C',4,'open',datetime('now'))`)
	db.Exec(`INSERT INTO bookings(id,user_id,route_id,camp_id,status,guests,idempotency_key,start_at,end_at,created_at,updated_at) VALUES('b','u','r','c','confirmed',2,'key',datetime('now','+1 day'),datetime('now','+2 day'),datetime('now'),datetime('now'))`)
	r := Bookings{DB: db}
	p, e := r.Query(context.Background(), BookingQuery{UserID: "u", Limit: 1})
	if e != nil || p.Total != 1 || len(p.Rows) != 1 {
		t.Fatalf("%+v %v", p, e)
	}
	n, e := r.Overlaps(context.Background(), CapacityWindow{CampID: "c", Start: time.Now().Add(24 * time.Hour), End: time.Now().Add(36 * time.Hour)})
	if e != nil || n != 2 {
		t.Fatalf("overlap %d %v", n, e)
	}
}
