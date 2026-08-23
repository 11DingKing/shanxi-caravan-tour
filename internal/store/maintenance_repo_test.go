package store

import (
	"context"
	"testing"
	"time"
)

func TestMaintenanceLifecycle(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO vehicles(id,plate,model,status,created_at) VALUES('v','晋A0003','RV','ready',datetime('now'))`)
	r := Maintenance{DB: db}
	if e := r.Create(context.Background(), MaintenanceRecord{ID: "m", VehicleID: "v", Kind: "brake", Status: "open", DueAt: time.Now().Add(time.Hour), CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	xs, e := r.Open(context.Background(), "v")
	if e != nil || len(xs) != 1 {
		t.Fatalf("%d %v", len(xs), e)
	}
	if e = r.Complete(context.Background(), "m", time.Now()); e != nil {
		t.Fatal(e)
	}
	xs, _ = r.Open(context.Background(), "v")
	if len(xs) != 0 {
		t.Fatal("still open")
	}
}
