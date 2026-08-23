package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
	"time"
)

func TestMaintenanceService(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO vehicles(id,plate,model,status,created_at) VALUES('v','晋A0101','RV','ready',datetime('now'))`)
	s := MaintenanceService{Records: store.Maintenance{DB: db}, Fleet: store.Vehicles{DB: db}}
	if e := s.Schedule(context.Background(), "m", "v", "oil", "annual", 1000, time.Now().Add(time.Hour)); e != nil {
		t.Fatal(e)
	}
	due, e := s.RequiresService(context.Background(), "v", time.Now())
	if e != nil || due {
		t.Fatalf("due %v %v", due, e)
	}
	if e = s.Complete(context.Background(), "m", "v", time.Now()); e != nil {
		t.Fatal(e)
	}
}
