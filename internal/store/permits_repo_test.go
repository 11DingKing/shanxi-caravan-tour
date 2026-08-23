package store

import (
	"context"
	"testing"
	"time"
)

func TestPermitWindow(t *testing.T) {
	db := testDB(t)
	r := Permits{DB: db}
	now := time.Now()
	p := Permit{ID: "p", RouteID: "r", VehicleID: "v", Status: "approved", Authority: "transport", Reference: "ref", ValidFrom: now.Add(-time.Hour), ValidTo: now.Add(time.Hour)}
	if e := r.Create(context.Background(), p); e != nil {
		t.Fatal(e)
	}
	got, e := r.Active(context.Background(), "r", "v", now)
	if e != nil || got.Reference != "ref" {
		t.Fatalf("%+v %v", got, e)
	}
	if _, e = r.Active(context.Background(), "r", "v", now.Add(2*time.Hour)); e == nil {
		t.Fatal("expired permit")
	}
}
