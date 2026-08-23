package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestVehicleVersionConflict(t *testing.T) {
	db := testDB(t)
	r := Vehicles{DB: db}
	if e := r.Create(context.Background(), domain.Vehicle{ID: "v", Plate: "晋A0001", Model: "RV", Status: domain.VehicleReady, Version: 1, CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	tx, _ := db.Begin()
	if e := r.SetStatus(context.Background(), tx, "v", domain.VehicleReady, domain.VehicleReserved, 99); e != domain.ErrConflict {
		t.Fatalf("got %v", e)
	}
	tx.Rollback()
}
