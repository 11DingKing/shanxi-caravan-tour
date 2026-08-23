package store

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
	"time"
)

func TestCampCapacityTransaction(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','r','x','published',datetime('now'))`)
	c := Camps{DB: db}
	if e := c.Create(context.Background(), domain.Camp{ID: "c", RouteID: "r", Name: "camp", Capacity: 3, Status: domain.CampOpen, Version: 1, CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	tx, _ := db.Begin()
	if e := c.Reserve(context.Background(), tx, "c", 2); e != nil {
		t.Fatal(e)
	}
	if e := tx.Commit(); e != nil {
		t.Fatal(e)
	}
	got, _ := c.Get(context.Background(), "c")
	if got.Occupied != 2 {
		t.Fatalf("occupied %d", got.Occupied)
	}
	tx, _ = db.Begin()
	if e := c.Reserve(context.Background(), tx, "c", 2); e != domain.ErrCapacity {
		t.Fatalf("capacity error %v", e)
	}
	tx.Rollback()
}
