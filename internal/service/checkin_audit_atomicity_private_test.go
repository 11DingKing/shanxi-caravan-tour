package service

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

func TestCheckInAuditFailureRollsBackBooking(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','U','admin',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','Shanxi','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','C',4,'open',datetime('now'))`)
	now := time.Now()
	tx, _ := db.Begin()
	bookings := store.Bookings{DB: db}
	bookings.Create(context.Background(), tx, domain.Booking{ID: "b1", UserID: "u", RouteID: "r", CampID: "c", Status: domain.BookingConfirmed, Guests: 1, IdempotencyKey: "k", StartAt: now.Add(time.Hour), EndAt: now.Add(2 * time.Hour), Version: 1, CreatedAt: now, UpdatedAt: now})
	_ = tx.Commit()
	if _, err := db.Exec(`CREATE TRIGGER reject_checkin_audit BEFORE INSERT ON audits BEGIN SELECT RAISE(FAIL, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	s := Checkins{DB: &store.TxRunner{DB: db}, Bookings: bookings, Audits: store.Audits{DB: db}}
	if _, err := s.CheckIn(context.Background(), "b1", domain.User{ID: "u", Role: domain.RoleAdmin}, "arrival", "req-1"); err == nil {
		t.Fatal("check-in unexpectedly succeeded")
	}
	b, _ := bookings.Get(context.Background(), "b1")
	if b.Status != domain.BookingConfirmed || b.Version != 1 {
		t.Fatalf("booking transition leaked after audit failure: status=%s version=%d", b.Status, b.Version)
	}
	var audits int
	db.QueryRow(`SELECT COUNT(*) FROM audits WHERE entity_id='b1'`).Scan(&audits)
	if audits != 0 {
		t.Fatalf("audit row persisted after rejected check-in: %d", audits)
	}
	if _, err := db.Exec(`DROP TRIGGER reject_checkin_audit`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckIn(context.Background(), "b1", domain.User{ID: "u", Role: domain.RoleAdmin}, "arrival", "req-2"); err != nil {
		t.Fatalf("check-in retry failed: %v", err)
	}
	b, _ = bookings.Get(context.Background(), "b1")
	if b.Status != domain.BookingCheckedIn || b.Version != 2 {
		t.Fatalf("retry did not check in booking: status=%s version=%d", b.Status, b.Version)
	}
}
