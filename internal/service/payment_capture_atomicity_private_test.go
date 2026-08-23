package service

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

func TestCaptureConflictRollsBackPayment(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO users(id,name,role,created_at) VALUES('u','U','traveler',datetime('now'))`)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','Shanxi','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','C',4,'open',datetime('now'))`)
	s := Payments{DB: &store.TxRunner{DB: db}, Bookings: store.Bookings{DB: db}, Payments: store.Payments{DB: db}}
	b := domain.Booking{ID: "b1", UserID: "u", RouteID: "r", CampID: "c", Status: domain.BookingPending, Guests: 1, IdempotencyKey: "k1", StartAt: time.Now().Add(time.Hour), EndAt: time.Now().Add(2 * time.Hour), Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	tx, _ := db.Begin()
	s.Bookings.Create(context.Background(), tx, b)
	s.Payments.Create(context.Background(), tx, domain.Payment{ID: "pay-b1", BookingID: "b1", AmountCents: 120000, Status: domain.PaymentPending, CreatedAt: time.Now(), UpdatedAt: time.Now()})
	_ = tx.Commit()
	if _, err := db.Exec(`CREATE TRIGGER reject_booking_confirmation BEFORE UPDATE OF status ON bookings WHEN NEW.status='confirmed' BEGIN SELECT RAISE(FAIL, 'booking changed'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Capture(context.Background(), "b1", "provider-1"); err == nil {
		t.Fatal("capture unexpectedly succeeded")
	}
	var paymentStatus, bookingStatus string
	db.QueryRow(`SELECT status FROM payments WHERE id='pay-b1'`).Scan(&paymentStatus)
	db.QueryRow(`SELECT status FROM bookings WHERE id='b1'`).Scan(&bookingStatus)
	if paymentStatus != string(domain.PaymentPending) || bookingStatus != string(domain.BookingPending) {
		t.Fatalf("partial capture persisted: payment=%s booking=%s", paymentStatus, bookingStatus)
	}
	if _, err := db.Exec(`DROP TRIGGER reject_booking_confirmation`); err != nil {
		t.Fatal(err)
	}
	if err := s.Capture(context.Background(), "b1", "provider-1"); err != nil {
		t.Fatalf("capture retry failed: %v", err)
	}
	db.QueryRow(`SELECT status FROM payments WHERE id='pay-b1'`).Scan(&paymentStatus)
	db.QueryRow(`SELECT status FROM bookings WHERE id='b1'`).Scan(&bookingStatus)
	if paymentStatus != string(domain.PaymentCaptured) || bookingStatus != string(domain.BookingConfirmed) {
		t.Fatalf("retry did not complete capture: payment=%s booking=%s", paymentStatus, bookingStatus)
	}
}
