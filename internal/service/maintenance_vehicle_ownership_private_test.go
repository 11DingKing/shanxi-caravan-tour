package service

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
)

func TestMaintenanceCompletionChecksVehicleOwnership(t *testing.T) {
	db := testDB(t)
	vehicles := store.Vehicles{DB: db}
	vehicles.Create(context.Background(), domain.Vehicle{ID: "v1", Plate: "A", Model: "van", Status: domain.VehicleReady, Version: 1, CreatedAt: time.Now()})
	vehicles.Create(context.Background(), domain.Vehicle{ID: "v2", Plate: "B", Model: "van", Status: domain.VehicleReady, Version: 1, CreatedAt: time.Now()})
	records := store.Maintenance{DB: db}
	if err := records.Create(context.Background(), store.MaintenanceRecord{ID: "m1", VehicleID: "v1", Kind: "brake", Status: "open", DueAt: time.Now().Add(time.Hour), Notes: "", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	s := MaintenanceService{Records: records, Fleet: vehicles}
	if err := s.Complete(context.Background(), "m1", "v2", time.Now()); err == nil {
		t.Fatal("completion for unrelated vehicle unexpectedly succeeded")
	}
	open, _ := records.Open(context.Background(), "v1")
	if len(open) != 1 || open[0].Status != "open" {
		t.Fatalf("maintenance ownership check leaked completion: %+v", open)
	}
	if err := s.Complete(context.Background(), "m1", "v1", time.Now()); err != nil {
		t.Fatalf("completion for owning vehicle failed: %v", err)
	}
	open, _ = records.Open(context.Background(), "v1")
	if len(open) != 0 {
		t.Fatalf("completed maintenance remains open: %+v", open)
	}
}
