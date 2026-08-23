package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
	"time"
)

func TestPermitService(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','x','published',datetime('now'))`)
	db.Exec(`INSERT INTO vehicles(id,plate,model,status,created_at) VALUES('v','晋A0102','RV','ready',datetime('now'))`)
	s := PermitsService{Permits: store.Permits{DB: db}, Routes: store.Routes{DB: db}, Fleet: store.Vehicles{DB: db}}
	now := time.Now()
	if e := s.Issue(context.Background(), store.Permit{ID: "p", RouteID: "r", VehicleID: "v", Status: "approved", Authority: "road", Reference: "R1", ValidFrom: now.Add(-time.Hour), ValidTo: now.Add(time.Hour)}); e != nil {
		t.Fatal(e)
	}
	if e := s.Check(context.Background(), "r", "v", now); e != nil {
		t.Fatal(e)
	}
}
