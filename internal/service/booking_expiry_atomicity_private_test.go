package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

func TestBookingJobFailureRollsBackReservation(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "booking.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err = store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`INSERT INTO users(id,name,role,created_at) VALUES('traveler-1','Traveler','traveler',datetime('now'))`,
		`INSERT INTO routes(id,name,region,status,created_at) VALUES('route-1','Yellow River Route','Shanxi','published',datetime('now'))`,
		`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('camp-1','route-1','Riverside Camp',4,'open',datetime('now'))`,
		`INSERT INTO vehicles(id,plate,model,status,created_at) VALUES('vehicle-1','晋A10001','RV','ready',datetime('now'))`,
	} {
		if _, err = db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	bookings := Bookings{
		DB:       &store.TxRunner{DB: db},
		Bookings: store.Bookings{DB: db},
		Camps:    store.Camps{DB: db},
		Vehicles: store.Vehicles{DB: db},
		Payments: store.Payments{DB: db},
		Jobs:     store.Jobs{DB: db},
	}
	if _, err = db.Exec(`CREATE TRIGGER reject_booking_expiry BEFORE INSERT ON jobs WHEN NEW.kind='booking-expiry' BEGIN SELECT RAISE(FAIL, 'job queue unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(4 * time.Hour)
	_, err = bookings.Create(context.Background(), domain.User{ID: "traveler-1", Role: domain.RoleTraveler}, "route-1", "camp-1", "vehicle-1", "booking-request-1", 2, start, start.Add(24*time.Hour))
	if err == nil {
		t.Fatal("booking unexpectedly succeeded while the expiry queue rejected its job")
	}
	for _, table := range []string{"bookings", "payments", "jobs"} {
		var count int
		if scanErr := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); scanErr != nil {
			t.Fatal(scanErr)
		}
		if count != 0 {
			t.Fatalf("%s retained %d rows after the failed booking", table, count)
		}
	}
	camp, err := bookings.Camps.Get(context.Background(), "camp-1")
	if err != nil {
		t.Fatal(err)
	}
	if camp.Occupied != 0 || camp.Version != 1 {
		t.Fatalf("camp reservation leaked after failure: occupied=%d version=%d", camp.Occupied, camp.Version)
	}
	vehicle, err := bookings.Vehicles.Get(context.Background(), "vehicle-1")
	if err != nil {
		t.Fatal(err)
	}
	if vehicle.Status != domain.VehicleReady || vehicle.Version != 1 {
		t.Fatalf("vehicle reservation leaked after failure: status=%s version=%d", vehicle.Status, vehicle.Version)
	}
	if _, err = db.Exec(`DROP TRIGGER reject_booking_expiry`); err != nil {
		t.Fatal(err)
	}
	booking, err := bookings.Create(context.Background(), domain.User{ID: "traveler-1", Role: domain.RoleTraveler}, "route-1", "camp-1", "vehicle-1", "booking-request-1", 2, start, start.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("retry after queue recovery failed: %v", err)
	}
	if booking.Status != domain.BookingPending {
		t.Fatalf("retry created booking with status %s", booking.Status)
	}
	var paymentStatus domain.PaymentStatus
	if err = db.QueryRow(`SELECT status FROM payments WHERE booking_id=?`, booking.ID).Scan(&paymentStatus); err != nil {
		t.Fatal(err)
	}
	if paymentStatus != domain.PaymentPending {
		t.Fatalf("retry created payment with status %s", paymentStatus)
	}
	var jobKind, payload, jobStatus string
	if err = db.QueryRow(`SELECT kind,payload,status FROM jobs WHERE id=?`, "job-"+booking.ID).Scan(&jobKind, &payload, &jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobKind != "booking-expiry" || payload != booking.ID || jobStatus != "queued" {
		t.Fatalf("retry created incomplete expiry job: kind=%s payload=%s status=%s", jobKind, payload, jobStatus)
	}
	camp, err = bookings.Camps.Get(context.Background(), "camp-1")
	if err != nil || camp.Occupied != 2 {
		t.Fatalf("retry did not reserve camp capacity: camp=%+v err=%v", camp, err)
	}
	vehicle, err = bookings.Vehicles.Get(context.Background(), "vehicle-1")
	if err != nil || vehicle.Status != domain.VehicleReserved {
		t.Fatalf("retry did not reserve vehicle: vehicle=%+v err=%v", vehicle, err)
	}
}
