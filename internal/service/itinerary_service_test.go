package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"testing"
)

func TestItineraryBuild(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','x','published',datetime('now'))`)
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','C',2,'open',datetime('now'))`)
	s := Itineraries{Routes: store.Routes{DB: db}, Camps: store.Camps{DB: db}}
	x, e := s.Build(context.Background(), "r")
	if e != nil || !s.CanTravel(x) {
		t.Fatalf("%+v %v", x, e)
	}
}
