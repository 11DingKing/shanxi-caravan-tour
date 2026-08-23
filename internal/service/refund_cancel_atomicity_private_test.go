package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

func TestCancelRefundFailureKeepsBookingAndResources(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "refund.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err = store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`INSERT INTO users(id,name,role,created_at) VALUES('traveler-1','Traveler','traveler',datetime('now'))`,
		`INSERT INTO routes(id,name,region,status,created_at) VALUES('route-1','Route','Shanxi','published',datetime('now'))`,
		`INSERT INTO camps(id,route_id,name,capacity,occupied,status,version,created_at) VALUES('camp-1','route-1','Camp',4,2,'open',2,datetime('now'))`,
		`INSERT INTO vehicles(id,plate,model,status,version,created_at) VALUES('vehicle-1','晋A20001','RV','reserved',2,datetime('now'))`,
		`INSERT INTO bookings(id,user_id,route_id,camp_id,vehicle_id,status,guests,idempotency_key,start_at,end_at,version,created_at,updated_at) VALUES('booking-1','traveler-1','route-1','camp-1','vehicle-1','confirmed',2,'refund-key-1',datetime('now','+2 hours'),datetime('now','+26 hours'),2,datetime('now'),datetime('now'))`,
		`INSERT INTO payments(id,booking_id,amount_cents,status,created_at,updated_at) VALUES('pay-booking-1','booking-1',240000,'captured',datetime('now'),datetime('now'))`,
	} {
		if _, err = db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	refunds := Refunds{DB: &store.TxRunner{DB: db}, Bookings: store.Bookings{DB: db}, Payments: store.Payments{DB: db}, Camps: store.Camps{DB: db}, Vehicles: store.Vehicles{DB: db}}
	if _, err = db.Exec(`CREATE TRIGGER reject_vehicle_release BEFORE UPDATE OF status ON vehicles WHEN NEW.status='ready' BEGIN SELECT RAISE(FAIL, 'fleet store unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	_, err = refunds.CancelWithRefund(context.Background(), "booking-1", domain.User{ID: "traveler-1", Role: domain.RoleTraveler}, time.Now())
	if err == nil {
		t.Fatal("cancel unexpectedly succeeded while vehicle release was rejected")
	}
	booking, err := refunds.Bookings.Get(context.Background(), "booking-1")
	if err != nil {
		t.Fatal(err)
	}
	if booking.Status != domain.BookingConfirmed || booking.Version != 2 {
		t.Fatalf("booking transition leaked after cancellation failure: status=%s version=%d", booking.Status, booking.Version)
	}
	camp, err := refunds.Camps.Get(context.Background(), "camp-1")
	if err != nil {
		t.Fatal(err)
	}
	if camp.Occupied != 2 || camp.Version != 2 {
		t.Fatalf("camp release leaked after cancellation failure: occupied=%d version=%d", camp.Occupied, camp.Version)
	}
	vehicle, err := refunds.Vehicles.Get(context.Background(), "vehicle-1")
	if err != nil {
		t.Fatal(err)
	}
	if vehicle.Status != domain.VehicleReserved || vehicle.Version != 2 {
		t.Fatalf("vehicle changed unexpectedly: status=%s version=%d", vehicle.Status, vehicle.Version)
	}
	if _, err = db.Exec(`DROP TRIGGER reject_vehicle_release`); err != nil {
		t.Fatal(err)
	}
	if _, err = refunds.CancelWithRefund(context.Background(), "booking-1", domain.User{ID: "traveler-1", Role: domain.RoleTraveler}, time.Now()); err != nil {
		t.Fatalf("retry after fleet recovery failed: %v", err)
	}
	booking, err = refunds.Bookings.Get(context.Background(), "booking-1")
	if err != nil || booking.Status != domain.BookingCancelled {
		t.Fatalf("retry did not cancel booking: booking=%+v err=%v", booking, err)
	}
	camp, err = refunds.Camps.Get(context.Background(), "camp-1")
	if err != nil || camp.Occupied != 0 {
		t.Fatalf("retry did not release camp: camp=%+v err=%v", camp, err)
	}
	vehicle, err = refunds.Vehicles.Get(context.Background(), "vehicle-1")
	if err != nil || vehicle.Status != domain.VehicleReady {
		t.Fatalf("retry did not release vehicle: vehicle=%+v err=%v", vehicle, err)
	}
}
